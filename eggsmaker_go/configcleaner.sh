#!/usr/bin/env bash
#
# ConfigCleaner 2.0 - limpieza conservadora de configuraciones huérfanas
# Compatible con Arch/Manjaro/BigLinux, Debian/Ubuntu y Fedora.
# No necesita root. Nunca elimina automáticamente.
#
# - Detecta carpetas de configuración/datos de aplicaciones ya no instaladas
#   (.config, .local/share, .local/state, .var/app de Flatpak y carpetas
#   ocultas directamente en HOME).
# - Intenta averiguar la FECHA REAL DE DESINSTALACIÓN leyendo los registros
#   del gestor de paquetes (pacman.log, dpkg.log*, dnf.rpm.log*, flatpak history).
#   Si no la encuentra, usa la última modificación de la carpeta.
# - Agrupa por antigüedad: 0-30 / 31-60 / 61-90 / más de 90 días.
# - Interfaz gráfica con yad (colores por grupo). Sin yad o sin entorno
#   gráfico usa el menú de terminal. Fuerza terminal con:  --tui
#
set -Eeuo pipefail
IFS=$'\n\t'

# yad necesita un locale UTF-8
case "${LC_ALL:-${LANG:-}}" in
  *UTF-8*|*utf8*|*UTF8*) ;;
  *) export LC_ALL=C.UTF-8 ;;
esac

VERSION="2.0"
HOME_DIR="${HOME:?No se pudo determinar HOME}"
LOG_DIR="${CC_LOG_DIR:-/var/log}"

declare -A INSTALLED=()
declare -A DESKTOP_IDS=()
declare -A REMOVED_DATE=()     # nombre -> YYYY-MM-DD de la última desinstalación registrada
# Carpetas cuyo nombre no coincide con el del paquete.
declare -A APP_ALIASES=(
  [mozilla]="firefox"
  [.mozilla]="firefox"
  [firefox]="firefox"
  [thunderbird]="thunderbird"
  [.thunderbird]="thunderbird"
)
declare -A SEEN=()
declare -A SIZE_BYTES=()
declare -A STATUS=()
declare -A REASON=()
declare -A DATE_TEXT=()
declare -A AGE_DAYS=()
declare -A BUCKET_OF=()
declare -a CANDIDATES=()
declare -a ORDERED=()
declare -a SELECTED=()
declare -a RESULT_LINES=()
declare -a GROUP_COUNT=(0 0 0 0 0)
declare -a GROUP_BYTES=(0 0 0 0 0)
TOTAL_BYTES=0
DELETED_COUNT=0
RECLAIMED_BYTES=0
WAIT_PID=""
FORCE_TUI=0
GUI_MODE=0
ERROR_LOG="/tmp/configcleaner-error.log"

# Grupos (índice 4 = sin fecha disponible)
BUCKET_LABELS=("0-30 días" "31-60 días" "61-90 días" "Más de 90 días" "Sin fecha")
# Colores pastel con texto oscuro (legibles en tema claro y oscuro)
BUCKET_BG=("#f5b7b1" "#fad7a0" "#f9e79f" "#abebc6" "#d5d8dc")
BUCKET_FG=("#1b1b1b" "#1b1b1b" "#1b1b1b" "#1b1b1b" "#1b1b1b")

# Colores de terminal
if [[ -t 1 && "${NO_COLOR:-}" == "" ]]; then
  RED=$'\033[31m'; GREEN=$'\033[32m'; YELLOW=$'\033[33m'
  BLUE=$'\033[34m'; CYAN=$'\033[36m'; BOLD=$'\033[1m'
  DIM=$'\033[2m'; RESET=$'\033[0m'
else
  RED=''; GREEN=''; YELLOW=''; BLUE=''; CYAN=''; BOLD=''; DIM=''; RESET=''
fi

# ---------------------------------------------------------------- utilidades

human() {
  numfmt --to=iec-i --suffix=B "${1:-0}" 2>/dev/null || printf '%s bytes' "${1:-0}"
}

bytes_of() {
  du -s --block-size=1 -- "$1" 2>/dev/null | awk '{print $1+0}'
}

esc() {  # escapa texto para el markup de yad
  local s="$1"
  s="${s//&/&amp;}"; s="${s//</&lt;}"; s="${s//>/&gt;}"
  printf '%s' "$s"
}

bucket_of_age() {
  local age="$1"
  if   (( age < 0 ));   then echo 4
  elif (( age <= 30 )); then echo 0
  elif (( age <= 60 )); then echo 1
  elif (( age <= 90 )); then echo 2
  else echo 3
  fi
}

# Modificación (mtime) más reciente de cualquier elemento dentro de la carpeta.
# Se usa mtime y no atime porque atime suele estar limitado por relatime/noatime.
# Devuelve: "fecha|días"  (días = -1 si no hay datos)
latest_activity() {
  local path="$1" epoch now age stamp
  epoch="$(find "$path" -printf '%T@\n' 2>/dev/null | awk 'BEGIN {m=0} $1>m {m=$1} END {if (m>0) printf "%.0f", m}')"
  if [[ -z "$epoch" ]]; then
    printf 'Sin datos|-1'
    return
  fi
  now="$(date +%s)"
  age=$(( (now - epoch) / 86400 ))
  if (( age < 0 )); then age=0; fi
  stamp="$(date -d "@$epoch" '+%Y-%m-%d' 2>/dev/null || printf 'Fecha desconocida')"
  printf '%s|%s' "$stamp" "$age"
}

# ---------------------------------------------- aplicaciones instaladas / logs

add_installed() {
  local id="${1,,}"
  if [[ -n "$id" ]]; then INSTALLED["$id"]=1; fi
  return 0
}

load_installed_apps() {
  local item
  if command -v pacman >/dev/null 2>&1; then
    while IFS= read -r item; do add_installed "$item"; done < <(pacman -Qq 2>/dev/null || true)
  fi
  if command -v dpkg-query >/dev/null 2>&1; then
    while IFS= read -r item; do
      item="${item%%:*}"
      add_installed "$item"
    done < <(dpkg-query -W -f='${binary:Package}\n' 2>/dev/null || true)
  fi
  if command -v rpm >/dev/null 2>&1; then
    while IFS= read -r item; do add_installed "$item"; done < <(rpm -qa --qf '%{NAME}\n' 2>/dev/null || true)
  fi
  if command -v flatpak >/dev/null 2>&1; then
    while IFS= read -r item; do
      [[ -n "$item" ]] || continue
      add_installed "$item"
      add_installed "${item##*.}"
    done < <(flatpak list --app --columns=application 2>/dev/null || true)
  fi
  if command -v snap >/dev/null 2>&1; then
    while IFS= read -r item; do
      [[ -n "$item" ]] || continue
      add_installed "$item"
    done < <(snap list 2>/dev/null | awk 'NR>1 {print $1}' || true)
  fi
}

load_desktop_ids() {
  local base file id
  for base in "$HOME_DIR/.local/share/applications" /usr/share/applications /usr/local/share/applications; do
    [[ -d "$base" ]] || continue
    while IFS= read -r -d '' file; do
      id="$(basename "$file" .desktop)"
      DESKTOP_IDS["${id,,}"]=1
    done < <(find "$base" -maxdepth 1 -type f -name '*.desktop' -print0 2>/dev/null)
  done
}

# Guarda la desinstalación más reciente de cada nombre.
set_removed() {
  local n="${1,,}" d="$2"
  [[ -n "$n" && "$d" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]] || return 0
  if [[ -z "${REMOVED_DATE[$n]+x}" || "$d" > "${REMOVED_DATE[$n]}" ]]; then
    REMOVED_DATE["$n"]="$d"
  fi
  return 0
}

# Lee los registros del gestor de paquetes para saber CUÁNDO se desinstaló algo.
load_removed_dates() {
  local d n t change app

  # Arch: [2026-01-05T10:22:33-0300] [ALPM] removed firefox (130-1)
  if [[ -r "$LOG_DIR/pacman.log" ]]; then
    while IFS=' ' read -r d n; do set_removed "$n" "$d"; done < <(
      awk 'match($0, /\[ALPM\] removed [^ ]+/) {
             n=substr($0, RSTART+15, RLENGTH-15); d=substr($0,2,10);
             if (!(n in D) || d > D[n]) D[n]=d }
           END { for (n in D) print D[n], tolower(n) }' "$LOG_DIR/pacman.log" 2>/dev/null || true)
  fi

  # Debian/Ubuntu: 2026-01-05 10:22:33 remove firefox:amd64 130 <none>
  while IFS=' ' read -r d n; do set_removed "$n" "$d"; done < <(
    { zcat -f "$LOG_DIR"/dpkg.log* 2>/dev/null || true; } | awk '
      $3=="remove" || $3=="purge" { n=$4; sub(/:.*/,"",n); d=$1;
                                    if (!(n in D) || d > D[n]) D[n]=d }
      END { for (n in D) print D[n], tolower(n) }' || true)

  # Fedora (dnf4): 2026-01-05T10:22:33-0300 SUBDEBUG Erase: foo-1.0-1.fc40.x86_64
  while IFS=' ' read -r d n; do set_removed "$n" "$d"; done < <(
    { zcat -f "$LOG_DIR"/dnf.rpm.log* 2>/dev/null || true; } | awk '
      $3 ~ /^Erase/ { n=$4; sub(/-[^-]+-[^-]+$/,"",n); d=substr($1,1,10);
                      if (!(n in D) || d > D[n]) D[n]=d }
      END { for (n in D) print D[n], tolower(n) }' || true)

  # Flatpak (si el historial del journal está disponible; mejor esfuerzo)
  if command -v flatpak >/dev/null 2>&1; then
    while IFS=$'\t' read -r t change app; do
      [[ "${change,,}" == uninstall* && -n "$app" ]] || continue
      d="$(date -d "$t" +%F 2>/dev/null || true)"
      [[ -n "$d" ]] && set_removed "$app" "$d"
    done < <(LC_ALL=C flatpak history --columns=time,change,application 2>/dev/null || true)
  fi
  return 0
}

lookup_removed() {
  local name="${1,,}" base canonical key
  base="${name#.}"
  canonical="${APP_ALIASES[$name]:-${APP_ALIASES[$base]:-}}"
  for key in "$name" "$base" "$canonical"; do
    if [[ -n "$key" && -n "${REMOVED_DATE[$key]+x}" ]]; then
      printf '%s' "${REMOVED_DATE[$key]}"
      return 0
    fi
  done
  return 0
}

# ----------------------------------------------------------- clasificación

# Devuelve 0 si el nombre corresponde a algo instalado.
classify_name() {
  local name="${1,,}" base
  base="${name##*/}"
  base="${base#.}"

  [[ -n "${INSTALLED[$name]+x}" ]] && return 0
  [[ -n "${INSTALLED[$base]+x}" ]] && return 0
  [[ -n "${DESKTOP_IDS[$name]+x}" ]] && return 0
  [[ -n "${DESKTOP_IDS[$base]+x}" ]] && return 0

  local canonical="${APP_ALIASES[$name]:-${APP_ALIASES[$base]:-}}"
  if [[ -n "$canonical" ]]; then
    [[ -n "${INSTALLED[$canonical]+x}" ]] && return 0
    [[ -n "${DESKTOP_IDS[$canonical]+x}" ]] && return 0
  fi
  return 1
}

is_generic_or_sensitive() {
  local n="${1,,}"
  case "$n" in
    .cache|.config|.local|.var|.ssh|.gnupg|.pki|\
    .dbus|.nv|.nvidia|.java|.wine|.steam|.bashrc.d|.profile.d|\
    .themes|.icons|.fonts|.kde|.qt|.gtkrc*|.xsession*|\
    applications|autostart|dconf|fontconfig|gtk-2.0|gtk-3.0|gtk-4.0|\
    systemd|mime|icons|fonts|themes|flatpak|dbus-1|gvfs-metadata|\
    keyrings|sounds|wallpapers|backgrounds|locale|man|trash|\
    cache|mesa_shader_cache|pip|npm|yarn|cargo|rustup|docker|kube|\
    containers)
      return 0 ;;
  esac
  return 1
}

add_candidate() {
  local path="$1" name parent bytes state reason activity stamp mage
  local rdate repoch rage now age datetext
  [[ -d "$path" && ! -L "$path" ]] || return 0
  [[ -n "${SEEN[$path]+x}" ]] && return 0
  SEEN["$path"]=1
  name="$(basename "$path")"
  parent="$(basename "$(dirname "$path")")"

  if is_generic_or_sensitive "$name"; then return 0; fi

  if [[ "$parent" == "app" && "$path" == "$HOME_DIR/.var/app/"* ]]; then
    if classify_name "$name"; then return 0; fi
    state="REVISAR"
    reason="ID Flatpak no encontrado entre las aplicaciones instaladas"
  elif classify_name "$name"; then
    return 0
  else
    if [[ "$path" == "$HOME_DIR/."* && "$(dirname "$path")" == "$HOME_DIR" ]]; then
      state="BAJA CERTEZA"
      reason="Carpeta oculta del HOME; podría ser usada por herramientas o scripts"
    else
      state="REVISAR"
      reason="Nombre sin coincidencia con paquetes ni archivos .desktop"
    fi
  fi

  bytes="$(bytes_of "$path")"
  SIZE_BYTES["$path"]="${bytes:-0}"

  # Antigüedad por defecto: última modificación dentro de la carpeta.
  activity="$(latest_activity "$path")"
  IFS='|' read -r stamp mage <<< "$activity"
  age="$mage"
  datetext="$stamp (últ. modif.)"

  # Si el gestor de paquetes registró la desinstalación, esa fecha manda.
  rdate="$(lookup_removed "$name")"
  if [[ -n "$rdate" ]]; then
    repoch="$(date -d "$rdate" +%s 2>/dev/null || true)"
    if [[ -n "$repoch" ]]; then
      now="$(date +%s)"
      rage=$(( (now - repoch) / 86400 ))
      if (( rage >= 0 )); then
        age="$rage"
        datetext="$rdate (desinstalada)"
        state="DESINSTALADA"
        reason="Desinstalación registrada el $rdate; última modificación de la carpeta: $stamp"
      fi
    fi
  fi

  AGE_DAYS["$path"]="$age"
  DATE_TEXT["$path"]="$datetext"
  BUCKET_OF["$path"]="$(bucket_of_age "$age")"
  STATUS["$path"]="$state"
  REASON["$path"]="$reason"
  CANDIDATES+=("$path")
}

scan_children() {
  local root="$1" dir
  [[ -d "$root" ]] || return 0
  while IFS= read -r -d '' dir; do
    add_candidate "$dir"
  done < <(find "$root" -mindepth 1 -maxdepth 1 -type d -print0 2>/dev/null)
}

# Ordena por grupo y, dentro de cada grupo, de más reciente a más antiguo.
build_order() {
  local b p rec
  ORDERED=()
  for b in 0 1 2 3 4; do
    while IFS= read -r -d '' rec; do
      ORDERED+=("${rec#*$'\t'}")
    done < <(
      for p in "${CANDIDATES[@]}"; do
        if [[ "${BUCKET_OF[$p]}" == "$b" ]]; then
          printf '%s\t%s\0' "${AGE_DAYS[$p]}" "$p"
        fi
      done | sort -z -n -t $'\t' -k1,1
    )
  done
}

compute_group_totals() {
  local p b
  GROUP_COUNT=(0 0 0 0 0)
  GROUP_BYTES=(0 0 0 0 0)
  TOTAL_BYTES=0
  for p in "${ORDERED[@]}"; do
    b="${BUCKET_OF[$p]}"
    GROUP_COUNT[b]=$(( GROUP_COUNT[b] + 1 ))
    GROUP_BYTES[b]=$(( GROUP_BYTES[b] + ${SIZE_BYTES[$p]:-0} ))
    TOTAL_BYTES=$(( TOTAL_BYTES + ${SIZE_BYTES[$p]:-0} ))
  done
}

scan_all() {
  CANDIDATES=(); ORDERED=(); SEEN=(); SIZE_BYTES=(); STATUS=(); REASON=()
  DATE_TEXT=(); AGE_DAYS=(); BUCKET_OF=()

  scan_children "$HOME_DIR/.config"
  scan_children "$HOME_DIR/.local/share"
  scan_children "$HOME_DIR/.local/state"
  scan_children "$HOME_DIR/.var/app"

  local dir
  while IFS= read -r -d '' dir; do
    [[ "$(basename "$dir")" == .* ]] || continue
    add_candidate "$dir"
  done < <(find "$HOME_DIR" -mindepth 1 -maxdepth 1 -type d -print0 2>/dev/null)

  build_order
  compute_group_totals
}

# ------------------------------------------------------------------ borrado

# Solo actúa sobre rutas directas bajo las ubicaciones permitidas.
# $1 = TRUE para mover a la papelera (gio trash), otro valor = borrado definitivo.
delete_selected() {
  local use_trash="$1" path parent bytes
  DELETED_COUNT=0; RECLAIMED_BYTES=0; RESULT_LINES=()
  for path in "${SELECTED[@]}"; do
    parent="$(dirname "$path")"
    case "$parent" in
      "$HOME_DIR/.config"|"$HOME_DIR/.local/share"|"$HOME_DIR/.local/state"|"$HOME_DIR/.var/app"|"$HOME_DIR")
        if [[ -d "$path" && ! -L "$path" ]]; then
          bytes="${SIZE_BYTES[$path]:-0}"
          if [[ "$use_trash" == "TRUE" ]]; then
            if gio trash -- "$path" 2>/dev/null; then
              DELETED_COUNT=$((DELETED_COUNT + 1))
              RESULT_LINES+=("OK   (a la papelera)  $path")
            else
              RESULT_LINES+=("ERROR (no se pudo mover a la papelera)  $path")
            fi
          else
            if rm -r --one-file-system -- "$path" 2>/dev/null; then
              DELETED_COUNT=$((DELETED_COUNT + 1))
              RECLAIMED_BYTES=$((RECLAIMED_BYTES + bytes))
              RESULT_LINES+=("OK   (eliminada)  $path")
            else
              RESULT_LINES+=("ERROR (no se pudo eliminar)  $path")
            fi
          fi
        else
          RESULT_LINES+=("OMITIDA (ya no existe o es un enlace)  $path")
        fi
        ;;
      *)
        RESULT_LINES+=("OMITIDA (fuera de las ubicaciones permitidas)  $path")
        ;;
    esac
  done
}

is_risky() {  # reciente, sin fecha o baja certeza
  local p="$1"
  [[ "${BUCKET_OF[$p]}" == "0" || "${BUCKET_OF[$p]}" == "4" || "${STATUS[$p]}" == "BAJA CERTEZA" ]]
}

# ===================================================================== GUI

gui_available() {
  command -v yad >/dev/null 2>&1 && [[ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]]
}

start_wait() {
  yad --title="ConfigCleaner" --image=system-search --center --on-top --no-buttons \
      --width=340 --text=$'Analizando carpetas...\nPuede tardar unos segundos.' \
      >/dev/null 2>&1 &
  WAIT_PID=$!
}

stop_wait() {
  if [[ -n "$WAIT_PID" ]]; then
    kill "$WAIT_PID" 2>/dev/null || true
    wait "$WAIT_PID" 2>/dev/null || true
    WAIT_PID=""
  fi
}

build_legend() {
  local b nl=$'\n'
  LEGEND="<b>Colores según antigüedad</b> (desde la desinstalación si el gestor la registró; si no, desde la última modificación):${nl}"
  for b in 0 1 2 3 4; do
    (( GROUP_COUNT[b] > 0 )) || continue
    LEGEND+="<span background='${BUCKET_BG[b]}' foreground='${BUCKET_FG[b]}'> ${BUCKET_LABELS[b]} </span> ${GROUP_COUNT[b]} carpeta(s), $(human "${GROUP_BYTES[b]}")     "
  done
  LEGEND+="${nl}${nl}<b>Total examinado: $(human "$TOTAL_BYTES")</b>  (espacio potencial, no una promesa exacta)${nl}"
  LEGEND+="Nada viene marcado. Tilda las carpetas que quieras eliminar; la decisión es tuya."
}

gui_confirm_and_delete() {
  local p total=0 risky=0 txt nl=$'\n' shown=0 res word trash rc=0
  local -a fields=()

  for p in "${SELECTED[@]}"; do
    total=$(( total + ${SIZE_BYTES[$p]:-0} ))
    if is_risky "$p"; then risky=$((risky + 1)); fi
  done

  if (( risky > 0 )); then
    if ! yad --question --image=dialog-warning --center --on-top --title="Atención" \
         --button="Volver:1" --button="Entiendo, continuar:0" \
         --text="Entre las seleccionadas hay <b>${risky}</b> carpeta(s) con actividad reciente (0-30 días), sin fecha o de baja certeza.${nl}${nl}Podrían pertenecer a una aplicación que todavía usás o a herramientas y scripts. ¿Continuar de todos modos?"; then
      return 1
    fi
  fi

  txt="Vas a procesar <b>${#SELECTED[@]}</b> carpeta(s). Espacio potencial: <b>$(human "$total")</b>${nl}${nl}"
  for p in "${SELECTED[@]}"; do
    if (( shown >= 12 )); then
      txt+="... y $(( ${#SELECTED[@]} - shown )) más${nl}"
      break
    fi
    txt+="• $(esc "$p")  ($(human "${SIZE_BYTES[$p]:-0}"))${nl}"
    shown=$((shown + 1))
  done

  fields+=(--field="Escribe ELIMINAR para confirmar" "")
  if command -v gio >/dev/null 2>&1; then
    fields+=(--field="Mover a la papelera (recomendado; el espacio se libera al vaciarla):CHK" TRUE)
  fi

  res="$(yad --form --title="Confirmación final" --center --on-top --width=640 \
            --image=dialog-warning --text="$txt" \
            --button="Cancelar:1" --button="Confirmar:0" \
            "${fields[@]}")" || rc=$?
  (( rc == 0 )) || return 1

  IFS='|' read -r word trash _ <<< "$res"
  trash="${trash:-FALSE}"
  if [[ "$word" != "ELIMINAR" ]]; then
    yad --info --center --on-top --text="Cancelado. No se borró nada." --button="Cerrar:0" || true
    return 1
  fi

  delete_selected "$trash"
  printf '%s\n' "${RESULT_LINES[@]}" | yad --text-info --title="Resultado" --center --on-top \
    --width=800 --height=420 --button="Cerrar:0" \
    --text="Procesadas: ${DELETED_COUNT} de ${#SELECTED[@]}.   $([[ "$trash" == "TRUE" ]] && echo "Están en la papelera: el espacio se libera al vaciarla." || echo "Espacio liberado: $(human "$RECLAIMED_BYTES")")" || true
  return 0
}

gui_main() {
  local out rc idx line i b p font
  local -a rows=()

  start_wait
  load_installed_apps; load_desktop_ids; load_removed_dates; scan_all
  stop_wait

  while true; do
    if ((${#ORDERED[@]} == 0)); then
      yad --info --center --on-top --title="ConfigCleaner" --button="Cerrar:0" \
          --text="No se encontraron carpetas candidatas." || true
      return 0
    fi

    build_legend
    rows=(); i=0
    for p in "${ORDERED[@]}"; do
      i=$((i + 1)); b="${BUCKET_OF[$p]}"
      font="Sans 10"
      [[ "${STATUS[$p]}" == "BAJA CERTEZA" ]] && font="Sans Bold 10"
      rows+=(FALSE "$i" "${BUCKET_LABELS[$b]}" "${STATUS[$p]}" "$(human "${SIZE_BYTES[$p]:-0}")" \
             "${DATE_TEXT[$p]}" "$p" "${BUCKET_BG[$b]}" "${BUCKET_FG[$b]}" "$font")
    done

    rc=0
    out="$(yad --list --checklist --title="ConfigCleaner $VERSION" --center \
        --width=1250 --height=680 --text="$LEGEND" \
        --separator='|' --print-column=2 --dclick-action=true \
        --column="Borrar:CHK" --column="N°:NUM" --column="Grupo" --column="Confianza" \
        --column="Tamaño" --column="Fecha" --column="Ruta" \
        --column=@back@ --column=@fore@ --column=@font@ \
        --button="Salir:1" --button="Revisar y eliminar seleccionadas:0" \
        "${rows[@]}")" || rc=$?
    (( rc == 0 )) || return 0

    SELECTED=()
    while IFS= read -r line; do
      idx="${line%%|*}"
      [[ "$idx" =~ ^[0-9]+$ ]] || continue
      (( idx >= 1 && idx <= ${#ORDERED[@]} )) || continue
      SELECTED+=("${ORDERED[$((idx - 1))]}")
    done <<< "$out"

    # Nada tildado: avisar y volver a la lista (no salir del programa).
    if ((${#SELECTED[@]} == 0)); then
      yad --info --center --on-top --button="Volver a la lista:0" \
          --text="No tildaste ninguna carpeta. Marca la casilla «Borrar» de las que quieras eliminar." || true
      continue
    fi

    if gui_confirm_and_delete; then
      # Hubo cambios: volver a analizar y mostrar la lista actualizada.
      start_wait; scan_all; stop_wait
    fi
  done
}

# ===================================================================== TUI

pause() {
  echo
  read -r -p "Presiona Enter para continuar..." _
}

header() {
  clear 2>/dev/null || true
  printf '%s%sConfigCleaner %s%s\n' "$BOLD" "$CYAN" "$VERSION" "$RESET"
  printf '%sLimpieza conservadora de configuraciones de usuario%s\n' "$DIM" "$RESET"
  printf '%s\n' "------------------------------------------------------------"
}

show_report() {
  local b p n idx
  header
  echo "${BOLD}Aplicaciones instaladas detectadas:${RESET} ${#INSTALLED[@]} identificadores"
  echo "${BOLD}Desinstalaciones registradas en logs:${RESET} ${#REMOVED_DATE[@]}"
  echo
  if ((${#ORDERED[@]} == 0)); then
    printf '%sNo se encontraron carpetas candidatas.%s\n' "$GREEN" "$RESET"
    return
  fi

  for b in 0 1 2 3 4; do
    n=${GROUP_COUNT[b]}
    (( n > 0 )) || continue
    printf '\n%s%s== %s ==%s  %s carpeta(s), %s\n' "$BOLD" "$BLUE" "${BUCKET_LABELS[b]}" "$RESET" "$n" "$(human "${GROUP_BYTES[b]}")"
    printf '%-4s %-13s %-11s %-6s %-30s %s\n' "N°" "CONFIANZA" "TAMAÑO" "DÍAS" "FECHA" "UBICACIÓN"
    printf '%s\n' "-----------------------------------------------------------------------------------------------"
    idx=0
    for p in "${ORDERED[@]}"; do
      idx=$((idx + 1))
      [[ "${BUCKET_OF[$p]}" == "$b" ]] || continue
      printf '%-4s %-13s %-11s %-6s %-30s %s\n' \
        "$idx" "${STATUS[$p]}" "$(human "${SIZE_BYTES[$p]:-0}")" "${AGE_DAYS[$p]}" "${DATE_TEXT[$p]}" "$p"
    done
  done

  echo
  printf '%sTotal potencial examinado: %s%s\n' "$BOLD" "$(human "$TOTAL_BYTES")" "$RESET"
  printf '%sNota: es espacio potencial, no una promesa de recuperación exacta.%s\n' "$DIM" "$RESET"
  echo
  echo "La antigüedad se cuenta desde la desinstalación si el gestor de paquetes la registró"
  echo "(DESINSTALADA); si no, desde la última modificación de la carpeta."
  echo "Los nombres no prueban por sí solos que una aplicación esté desinstalada."
}

choose_bucket() {
  local sel
  {
    echo
    echo "Grupo a revisar:"
    echo "  1) 0-30 días     2) 31-60 días   3) 61-90 días"
    echo "  4) Más de 90 días  5) Sin fecha    6) Todos"
  } >&2
  read -r -p "Opción: " sel
  case "$sel" in
    1) echo 0 ;; 2) echo 1 ;; 3) echo 2 ;; 4) echo 3 ;; 5) echo 4 ;; 6) echo all ;;
    *) echo "" ;;
  esac
}

tui_review_and_delete() {
  local scope="$1" path answer total_bytes=0 use_trash="FALSE" i=0 count
  local -a pool=()
  SELECTED=()

  for path in "${ORDERED[@]}"; do
    if [[ "$scope" == "all" || "${BUCKET_OF[$path]}" == "$scope" ]]; then
      pool+=("$path")
    fi
  done
  count=${#pool[@]}
  if (( count == 0 )); then echo "No hay carpetas en esa selección."; return; fi

  for path in "${pool[@]}"; do
    i=$((i + 1))
    header
    echo "${BOLD}Revisión individual ($i de $count)${RESET}"
    echo
    printf 'Carpeta: %s\n' "$path"
    printf 'Tamaño: %s\n' "$(human "${SIZE_BYTES[$path]:-0}")"
    printf 'Clasificación: %s\n' "${STATUS[$path]}"
    printf 'Fecha: %s\n' "${DATE_TEXT[$path]}"
    printf 'Antigüedad: %s días (grupo %s)\n' "${AGE_DAYS[$path]}" "${BUCKET_LABELS[${BUCKET_OF[$path]}]}"
    printf 'Motivo: %s\n\n' "${REASON[$path]}"
    if is_risky "$path"; then
      printf '%sPrecaución: actividad reciente, sin fecha o baja certeza; comprueba su uso.%s\n' "$YELLOW" "$RESET"
    fi
    read -r -p "¿Eliminar esta carpeta? [s/N/q=terminar revisión]: " answer
    if [[ "$answer" =~ ^[sS]$ ]]; then SELECTED+=("$path")
    elif [[ "$answer" =~ ^[qQ]$ ]]; then break
    fi
  done

  if ((${#SELECTED[@]} == 0)); then echo; echo "No seleccionaste carpetas para eliminar."; return; fi

  header
  echo "${BOLD}Confirmación final${RESET}"
  for path in "${SELECTED[@]}"; do
    total_bytes=$((total_bytes + ${SIZE_BYTES[$path]:-0}))
    printf '  %s  (%s)\n' "$path" "$(human "${SIZE_BYTES[$path]:-0}")"
  done
  echo
  printf 'Carpetas seleccionadas: %s | Espacio potencial: %s\n\n' "${#SELECTED[@]}" "$(human "$total_bytes")"
  if command -v gio >/dev/null 2>&1; then
    read -r -p "¿Mover a la papelera en lugar de borrar definitivamente? [S/n]: " answer
    if [[ ! "$answer" =~ ^[nN]$ ]]; then use_trash="TRUE"; fi
  fi
  read -r -p "Escribe ELIMINAR para confirmar: " answer
  [[ "$answer" == "ELIMINAR" ]] || { echo "Cancelado. No se borró nada."; return; }

  delete_selected "$use_trash"
  echo
  printf '%s\n' "${RESULT_LINES[@]}"
  echo
  printf '%sCarpetas procesadas: %s%s\n' "$BOLD" "$DELETED_COUNT" "$RESET"
  printf '%sEspacio liberado ahora: %s%s\n' "$BOLD" "$(human "$RECLAIMED_BYTES")" "$RESET"
}

tui_main() {
  local option scope
  echo "Detectando aplicaciones instaladas y registros de desinstalación..."
  load_installed_apps; load_desktop_ids; load_removed_dates

  while true; do
    header
    echo "1) Analizar y mostrar informe (agrupado por antigüedad)"
    echo "2) Analizar y revisar/eliminar individualmente"
    echo "3) Salir"
    echo
    read -r -p "Selecciona una opción: " option
    case "$option" in
      1) echo "Analizando..."; scan_all; show_report; pause ;;
      2)
        echo "Analizando..."; scan_all; show_report
        scope="$(choose_bucket)"
        if [[ -z "$scope" ]]; then echo "Opción no válida."; else tui_review_and_delete "$scope"; fi
        pause ;;
      3) exit 0 ;;
      *) echo "Opción no válida."; sleep 1 ;;
    esac
  done
}

# ==================================================================== main

on_exit() {
  local rc=$?
  stop_wait
  if (( rc != 0 && GUI_MODE == 1 )); then
    yad --error --center --on-top --title="ConfigCleaner" --button="Cerrar:0" \
        --text="El programa terminó por un error (código ${rc}). Detalle en: ${ERROR_LOG}" 2>/dev/null || true
  fi
}

main() {
  local arg
  for arg in "$@"; do
    case "$arg" in
      --tui) FORCE_TUI=1 ;;
      -h|--help)
        echo "Uso: $(basename "$0") [--tui]"
        echo "  Sin opciones usa la interfaz yad si está disponible; --tui fuerza la terminal."
        exit 0 ;;
      *) echo "Opción desconocida: $arg" >&2; exit 2 ;;
    esac
  done

  [[ "$HOME_DIR" != "/" && -d "$HOME_DIR" ]] || { echo "HOME no válido."; exit 1; }
  trap 'printf "[%s] Error en la línea %s: %s\n" "$(date +%T)" "$LINENO" "$BASH_COMMAND" >> "$ERROR_LOG"' ERR
  trap on_exit EXIT

  if (( FORCE_TUI == 0 )) && gui_available; then
    GUI_MODE=1
    gui_main
  else
    if (( FORCE_TUI == 0 )); then
      echo "yad no está disponible o no hay entorno gráfico; usando la terminal."
      echo "Para la interfaz gráfica: sudo pacman -S yad | sudo apt install yad | sudo dnf install yad"
      sleep 2
    fi
    tui_main
  fi
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
