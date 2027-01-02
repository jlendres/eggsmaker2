package main

// tr devuelve la traducción de una cadena de interfaz. El español es la fuente
// original y el idioma predeterminado; las cadenas técnicas se conservan.
func tr(lang, source string) string {
	if lang == "" || lang == "es" {
		return source
	}
	if translated, ok := translations[lang][source]; ok {
		return translated
	}
	if translated, ok := extraTranslations[lang][source]; ok {
		return translated
	}
	if translated, ok := appearanceTranslations[lang][source]; ok {
		return translated
	}
	if translated, ok := eggsConfigTranslations[lang][source]; ok {
		return translated
	}
	return source
}

func validLanguage(lang string) bool {
	switch lang {
	case "es", "en", "pt", "it":
		return true
	}
	return false
}

var translations = map[string]map[string]string{
	"en": {
		"Idioma:": "Language:", "Eggsmaker Go": "Eggsmaker Go", "Penguins Eggs: %s   |   Distribución: %s": "Penguins Eggs: %s   |   Distribution: %s", "   |   ADVERTENCIA: eggs no está instalado": "   |   WARNING: eggs is not installed", "Eggsmaker Go iniciado.\nLos registros de los procesos aparecerán aquí.\n": "Eggsmaker Go started.\nProcess output will appear here.\n", "Listo": "Ready", "Generar ISO personalizada": "Build custom ISO", "Instalación Live (Calamares / Krill)": "Live installation (Calamares / Krill)", "Gestor de paquetes": "Package manager", "Editar configuración de Penguins Eggs": "Edit Penguins Eggs configuration", "Limpiar visor": "Clear output", "Salir": "Exit", "Terminal / salida de procesos": "Terminal / process output",
		"Configuración de escritorio": "Desktop configuration", "¿Deseás copiar la configuración del escritorio con 'eggs tools skel'?": "Do you want to copy the desktop configuration with 'eggs tools skel'?", "Clonación": "Cloning", "¿Deseás crear un clon del sistema (--clone)?": "Do you want to create a system clone (--clone)?", "Confirmar generación": "Confirm build", "Se limpiarán los temporales de Eggs y se iniciará la creación de la ISO. ¿Continuar?": "Eggs temporary files will be cleaned and ISO creation will start. Continue?", "Configuración de Penguins Eggs": "Penguins Eggs configuration", "¿Deseás editar la configuración con 'eggs config'? Los cambios se guardan desde el propio asistente.": "Do you want to edit the configuration with 'eggs config'? Changes are saved in the wizard.", "Generando ISO: progreso indeterminado; se muestran etapas y salida real.": "Building ISO: progress is indeterminate; stages and actual output are shown.", "La generación terminó con errores": "Build finished with errors", "Generación finalizada": "Build completed", "No se encontró un archivo ISO en /home/eggs. Revisá el visor de salida.": "No ISO file was found in /home/eggs. Check the output viewer.", "ISO generada": "ISO created", "Archivo encontrado:\n": "File found:\n", "Copiar ISO": "Copy ISO", "El destino seleccionado es el mismo archivo de origen.": "The selected destination is the same as the source file.", "Sobrescribir archivo": "Overwrite file", "Ya existe ": "Already exists: ", "¿Deseás reemplazarlo?": "Do you want to replace it?", "Copiando ISO...": "Copying ISO...", "Error durante la copia": "Copy error", "Copia completada: ": "Copy completed: ", "Copia completada": "Copy completed", "¿Deseás copiar la ISO a otra ubicación?": "Do you want to copy the ISO to another location?", "Limpieza": "Cleanup", "¿Deseás eliminar los archivos temporales de construcción con 'eggs kill'?": "Do you want to remove temporary build files with 'eggs kill'?", "Limpieza finalizada": "Cleanup completed", "El proceso de limpieza de archivos temporales finalizó correctamente.": "Temporary files were cleaned successfully.", "Ejecutar": "Run", "Cancelar": "Cancel", "Seleccioná el instalador:": "Select the installer:", "Distribución no reconocida: sólo se admiten Debian y Arch.": "Unrecognized distribution: only Debian and Arch are supported.",
		"Las listas se guardan en ": "Lists are saved in ", ". Primero recopilá las listas del sistema.": ". First collect the system package lists.", "1. Recopilar listas": "1. Collect lists", "Listas actualizadas en ": "Lists updated in ", "2. Instalar lista nativa": "2. Install native list", "Instalar lista AUR (Arch)": "Install AUR list (Arch)", "Instalar lista Chaotic-AUR": "Install Chaotic-AUR list", "Instalar lista Flatpak": "Install Flatpak list", "3. Desinstalar paquetes": "3. Uninstall packages", "Paquetes del sistema": "System packages", "4. Desinstalar paquetes AUR": "4. Uninstall AUR packages", "Paquetes AUR": "AUR packages", "Desinstalar paquetes Chaotic-AUR": "Uninstall Chaotic-AUR packages", "Paquetes Chaotic-AUR": "Chaotic-AUR packages", "5. Desinstalar Flatpaks": "5. Uninstall Flatpaks", "Aplicaciones Flatpak": "Flatpak applications", "Vaciar listas guardadas": "Clear saved lists", "Vaciar listas": "Clear lists", "Se eliminarán únicamente los archivos de listas de paquetes de Eggsmaker. ¿Continuar?": "Only Eggsmaker package-list files will be deleted. Continue?", "Listas eliminadas.": "Lists deleted.", "Abrir carpeta de listas": "Open lists folder", "La instalación/restauración requiere listas compatibles con la misma familia de distribución.": "Installation/restoration requires lists compatible with the same distribution family.", "Seleccionar todos": "Select all", "Deseleccionar todos": "Deselect all", "La selección guardada se conservará para la próxima sesión.": "The saved selection will be kept for the next session.", "Guardar selección": "Save selection", "Error al guardar: ": "Error saving: ", "Selección guardada: %d elementos.": "Selection saved: %d items.", "Seleccioná los elementos que querés quitar:": "Select the items you want to remove:", "No existe la lista. Primero utilizá 'Recopilar listas'.": "The list does not exist. First use 'Collect lists'.", "La lista está vacía.": "The list is empty.", "Desinstalar seleccionados": "Uninstall selected", "Cerrar": "Close", "Confirmar desinstalación": "Confirm uninstall", "Se quitarán %d elementos. ¿Continuar?": "%d items will be removed. Continue?", "Instalar paquetes": "Install packages", "Seleccioná los paquetes que querés instalar/restaurar:": "Select the packages you want to install/restore:", "Instalar seleccionados": "Install selected", "Confirmar instalación": "Confirm installation", "Se instalarán %d paquetes de la lista %s. ¿Continuar?": "%d packages from the %s list will be installed. Continue?",
	},
	"pt": {
		"Idioma:": "Idioma:", "Eggsmaker Go": "Eggsmaker Go", "Penguins Eggs: %s   |   Distribución: %s": "Penguins Eggs: %s   |   Distribuição: %s", "   |   ADVERTENCIA: eggs no está instalado": "   |   AVISO: eggs não está instalado", "Eggsmaker Go iniciado.\nLos registros de los procesos aparecerán aquí.\n": "Eggsmaker Go iniciado.\nA saída dos processos aparecerá aqui.\n", "Listo": "Pronto", "Generar ISO personalizada": "Gerar ISO personalizada", "Instalación Live (Calamares / Krill)": "Instalação Live (Calamares / Krill)", "Gestor de paquetes": "Gerenciador de pacotes", "Editar configuración de Penguins Eggs": "Editar configuração do Penguins Eggs", "Limpiar visor": "Limpar visor", "Salir": "Sair", "Terminal / salida de procesos": "Terminal / saída dos processos",
		"Configuración de escritorio": "Configuração da área de trabalho", "¿Deseás copiar la configuración del escritorio con 'eggs tools skel'?": "Deseja copiar a configuração da área de trabalho com 'eggs tools skel'?", "Clonación": "Clonagem", "¿Deseás crear un clon del sistema (--clone)?": "Deseja criar um clone do sistema (--clone)?", "Confirmar generación": "Confirmar geração", "Se limpiarán los temporales de Eggs y se iniciará la creación de la ISO. ¿Continuar?": "Os arquivos temporários do Eggs serão removidos e a criação da ISO será iniciada. Continuar?", "Configuración de Penguins Eggs": "Configuração do Penguins Eggs", "¿Deseás editar la configuración con 'eggs config'? Los cambios se guardan desde el propio asistente.": "Deseja editar a configuração com 'eggs config'? As alterações são salvas no próprio assistente.", "Generando ISO: progreso indeterminado; se muestran etapas y salida real.": "Gerando ISO: o progresso é indeterminado; as etapas e a saída real são exibidas.", "La generación terminó con errores": "A geração terminou com erros", "Generación finalizada": "Geração concluída", "No se encontró un archivo ISO en /home/eggs. Revisá el visor de salida.": "Nenhum arquivo ISO foi encontrado em /home/eggs. Verifique o visor de saída.", "ISO generada": "ISO gerada", "Archivo encontrado:\n": "Arquivo encontrado:\n", "Copiar ISO": "Copiar ISO", "El destino seleccionado es el mismo archivo de origen.": "O destino selecionado é o mesmo arquivo de origem.", "Sobrescribir archivo": "Sobrescrever arquivo", "Ya existe ": "Já existe ", "¿Deseás reemplazarlo?": "Deseja substituí-lo?", "Copiando ISO...": "Copiando ISO...", "Error durante la copia": "Erro durante a cópia", "Copia completada: ": "Cópia concluída: ", "Copia completada": "Cópia concluída", "¿Deseás copiar la ISO a otra ubicación?": "Deseja copiar a ISO para outro local?", "Limpieza": "Limpeza", "¿Deseás eliminar los archivos temporales de construcción con 'eggs kill'?": "Deseja remover os arquivos temporários de compilação com 'eggs kill'?", "Limpieza finalizada": "Limpeza concluída", "El proceso de limpieza de archivos temporales finalizó correctamente.": "O processo de limpeza dos arquivos temporários foi concluído com sucesso.", "Ejecutar": "Executar", "Cancelar": "Cancelar", "Seleccioná el instalador:": "Selecione o instalador:", "Distribución no reconocida: sólo se admiten Debian y Arch.": "Distribuição não reconhecida: somente Debian e Arch são aceitos.",
		"Las listas se guardan en ": "As listas são salvas em ", ". Primero recopilá las listas del sistema.": ". Primeiro colete as listas do sistema.", "1. Recopilar listas": "1. Coletar listas", "Listas actualizadas en ": "Listas atualizadas em ", "2. Instalar lista nativa": "2. Instalar lista nativa", "Instalar lista AUR (Arch)": "Instalar lista AUR (Arch)", "Instalar lista Chaotic-AUR": "Instalar lista Chaotic-AUR", "Instalar lista Flatpak": "Instalar lista Flatpak", "3. Desinstalar paquetes": "3. Desinstalar pacotes", "Paquetes del sistema": "Pacotes do sistema", "4. Desinstalar paquetes AUR": "4. Desinstalar pacotes AUR", "Paquetes AUR": "Pacotes AUR", "Desinstalar paquetes Chaotic-AUR": "Desinstalar pacotes Chaotic-AUR", "Paquetes Chaotic-AUR": "Pacotes Chaotic-AUR", "5. Desinstalar Flatpaks": "5. Desinstalar Flatpaks", "Aplicaciones Flatpak": "Aplicativos Flatpak", "Vaciar listas guardadas": "Limpar listas salvas", "Vaciar listas": "Limpar listas", "Se eliminarán únicamente los archivos de listas de paquetes de Eggsmaker. ¿Continuar?": "Somente os arquivos de listas de pacotes do Eggsmaker serão removidos. Continuar?", "Listas eliminadas.": "Listas removidas.", "Abrir carpeta de listas": "Abrir pasta das listas", "La instalación/restauración requiere listas compatibles con la misma familia de distribución.": "A instalação/restauração requer listas compatíveis com a mesma família de distribuição.", "Seleccionar todos": "Selecionar todos", "Deseleccionar todos": "Desmarcar todos", "La selección guardada se conservará para la próxima sesión.": "A seleção salva será mantida para a próxima sessão.", "Guardar selección": "Salvar seleção", "Error al guardar: ": "Erro ao salvar: ", "Selección guardada: %d elementos.": "Seleção salva: %d itens.", "Seleccioná los elementos que querés quitar:": "Selecione os itens que deseja remover:", "No existe la lista. Primero utilizá 'Recopilar listas'.": "A lista não existe. Primeiro use 'Coletar listas'.", "La lista está vacía.": "A lista está vazia.", "Desinstalar seleccionados": "Desinstalar selecionados", "Cerrar": "Fechar", "Confirmar desinstalación": "Confirmar desinstalação", "Se quitarán %d elementos. ¿Continuar?": "%d itens serão removidos. Continuar?", "Instalar paquetes": "Instalar pacotes", "Seleccioná los paquetes que querés instalar/restaurar:": "Selecione os pacotes que deseja instalar/restaurar:", "Instalar seleccionados": "Instalar selecionados", "Confirmar instalación": "Confirmar instalação", "Se instalarán %d paquetes de la lista %s. ¿Continuar?": "%d pacotes da lista %s serão instalados. Continuar?",
	},
	"it": {
		"Idioma:": "Lingua:", "Eggsmaker Go": "Eggsmaker Go", "Penguins Eggs: %s   |   Distribución: %s": "Penguins Eggs: %s   |   Distribuzione: %s", "   |   ADVERTENCIA: eggs no está instalado": "   |   ATTENZIONE: eggs non è installato", "Eggsmaker Go iniciado.\nLos registros de los procesos aparecerán aquí.\n": "Eggsmaker Go avviato.\nL'output dei processi apparirà qui.\n", "Listo": "Pronto", "Generar ISO personalizada": "Crea ISO personalizzata", "Instalación Live (Calamares / Krill)": "Installazione Live (Calamares / Krill)", "Gestor de paquetes": "Gestore pacchetti", "Editar configuración de Penguins Eggs": "Modifica configurazione di Penguins Eggs", "Limpiar visor": "Pulisci visualizzatore", "Salir": "Esci", "Terminal / salida de procesos": "Terminale / output dei processi",
		"Configuración de escritorio": "Configurazione del desktop", "¿Deseás copiar la configuración del escritorio con 'eggs tools skel'?": "Vuoi copiare la configurazione del desktop con 'eggs tools skel'?", "Clonación": "Clonazione", "¿Deseás crear un clon del sistema (--clone)?": "Vuoi creare un clone del sistema (--clone)?", "Confirmar generación": "Conferma creazione", "Se limpiarán los temporales de Eggs y se iniciará la creación de la ISO. ¿Continuar?": "I file temporanei di Eggs verranno eliminati e inizierà la creazione della ISO. Continuare?", "Configuración de Penguins Eggs": "Configurazione di Penguins Eggs", "¿Deseás editar la configuración con 'eggs config'? Los cambios se guardan desde el propio asistente.": "Vuoi modificare la configurazione con 'eggs config'? Le modifiche vengono salvate nella procedura guidata.", "Generando ISO: progreso indeterminado; se muestran etapas y salida real.": "Creazione ISO: avanzamento indeterminato; vengono mostrate le fasi e l'output effettivo.", "La generación terminó con errores": "Creazione terminata con errori", "Generación finalizada": "Creazione completata", "No se encontró un archivo ISO en /home/eggs. Revisá el visor de salida.": "Nessun file ISO trovato in /home/eggs. Controlla il visualizzatore dell'output.", "ISO generada": "ISO creata", "Archivo encontrado:\n": "File trovato:\n", "Copiar ISO": "Copia ISO", "El destino seleccionado es el mismo archivo de origen.": "La destinazione selezionata è lo stesso file di origine.", "Sobrescribir archivo": "Sovrascrivi file", "Ya existe ": "Esiste già ", "¿Deseás reemplazarlo?": "Vuoi sostituirlo?", "Copiando ISO...": "Copia ISO in corso...", "Error durante la copia": "Errore durante la copia", "Copia completada: ": "Copia completata: ", "Copia completada": "Copia completata", "¿Deseás copiar la ISO a otra ubicación?": "Vuoi copiare la ISO in un'altra posizione?", "Limpieza": "Pulizia", "¿Deseás eliminar los archivos temporales de construcción con 'eggs kill'?": "Vuoi eliminare i file temporanei di compilazione con 'eggs kill'?", "Limpieza finalizada": "Pulizia completata", "El proceso de limpieza de archivos temporales finalizó correctamente.": "La pulizia dei file temporanei è stata completata correttamente.", "Ejecutar": "Esegui", "Cancelar": "Annulla", "Seleccioná el instalador:": "Seleziona il programma di installazione:", "Distribución no reconocida: sólo se admiten Debian y Arch.": "Distribuzione non riconosciuta: sono supportate solo Debian e Arch.",
		"Las listas se guardan en ": "Gli elenchi sono salvati in ", ". Primero recopilá las listas del sistema.": ". Per prima cosa raccogli gli elenchi dei pacchetti di sistema.", "1. Recopilar listas": "1. Raccogli elenchi", "Listas actualizadas en ": "Elenchi aggiornati in ", "2. Instalar lista nativa": "2. Installa elenco nativo", "Instalar lista AUR (Arch)": "Installa elenco AUR (Arch)", "Instalar lista Chaotic-AUR": "Installa elenco Chaotic-AUR", "Instalar lista Flatpak": "Installa elenco Flatpak", "3. Desinstalar paquetes": "3. Disinstalla pacchetti", "Paquetes del sistema": "Pacchetti di sistema", "4. Desinstalar paquetes AUR": "4. Disinstalla pacchetti AUR", "Paquetes AUR": "Pacchetti AUR", "Desinstalar paquetes Chaotic-AUR": "Disinstalla pacchetti Chaotic-AUR", "Paquetes Chaotic-AUR": "Pacchetti Chaotic-AUR", "5. Desinstalar Flatpaks": "5. Disinstalla Flatpak", "Aplicaciones Flatpak": "Applicazioni Flatpak", "Vaciar listas guardadas": "Svuota elenchi salvati", "Vaciar listas": "Svuota elenchi", "Se eliminarán únicamente los archivos de listas de paquetes de Eggsmaker. ¿Continuar?": "Verranno eliminati solo i file degli elenchi pacchetti di Eggsmaker. Continuare?", "Listas eliminadas.": "Elenchi eliminati.", "Abrir carpeta de listas": "Apri cartella elenchi", "La instalación/restauración requiere listas compatibles con la misma familia de distribución.": "L'installazione/il ripristino richiede elenchi compatibili con la stessa famiglia di distribuzione.", "Seleccionar todos": "Seleziona tutto", "Deseleccionar todos": "Deseleziona tutto", "La selección guardada se conservará para la próxima sesión.": "La selezione salvata verrà mantenuta per la prossima sessione.", "Guardar selección": "Salva selezione", "Error al guardar: ": "Errore durante il salvataggio: ", "Selección guardada: %d elementos.": "Selezione salvata: %d elementi.", "Seleccioná los elementos que querés quitar:": "Seleziona gli elementi da rimuovere:", "No existe la lista. Primero utilizá 'Recopilar listas'.": "L'elenco non esiste. Usa prima 'Raccogli elenchi'.", "La lista está vacía.": "L'elenco è vuoto.", "Desinstalar seleccionados": "Disinstalla selezionati", "Cerrar": "Chiudi", "Confirmar desinstalación": "Conferma disinstallazione", "Se quitarán %d elementos. ¿Continuar?": "Verranno rimossi %d elementi. Continuare?", "Instalar paquetes": "Installa pacchetti", "Seleccioná los paquetes que querés instalar/restaurar:": "Seleziona i pacchetti da installare/ripristinare:", "Instalar seleccionados": "Installa selezionati", "Confirmar instalación": "Conferma installazione", "Se instalarán %d paquetes de la lista %s. ¿Continuar?": "Verranno installati %d pacchetti dall'elenco %s. Continuare?",
	},
}

var extraTranslations = map[string]map[string]string{
	"en": {
		"Instalar/Actualizar Penguins Eggs":                                             "Install/Update Penguins Eggs",
		"Se descargará y ejecutará el instalador oficial de Penguins Eggs. ¿Continuar?": "The official Penguins Eggs installer will be downloaded and executed. Continue?",
		"El proceso de instalación/actualización finalizó.":                             "The installation/update process finished.",
		"Depurar archivos de carpetas del usuario":                                      "Clean files in user folders",
		"Elegí qué proceso ejecutar:":                                                   "Choose what process to run:",
		"Seleccioná una opción antes de continuar.":                                     "Select one option before continuing.",
		"No hay carpetas visibles del usuario.":                                         "There are no visible user folders.",
		"Elegí las carpetas que querés inspeccionar:":                                   "Choose the folders you want to inspect:",
		"No hay carpetas seleccionadas.":                                                "No folders selected.",
		"Buscando archivos antiguos...":                                                 "Searching for old files...",
		"No se encontraron archivos antiguos en las carpetas seleccionadas.":            "No old files were found in the selected folders.",
		"Archivos antiguos de las carpetas seleccionadas:":                              "Old files in the selected folders:",
		"No hay archivos seleccionados.":                                                "No files selected.",
		"Se eliminarán %d archivos antiguos. ¿Continuar?":                               "%d old files will be deleted. Continue?",
		"Espacio recuperable: ":                                                         "Recoverable space: ",
		"Aplicaciones AppImage del usuario":                                             "User AppImage applications",
		"Recopilar AppImages":                                                           "Collect AppImages",
		"Se encontraron %d AppImages.":                                                  "Found %d AppImages.",
		"Desinstalar AppImages":                                                         "Uninstall AppImages",
		"Abrir carpeta del usuario":                                                     "Open user folder",
		"No existe la lista. Primero utilizá 'Recopilar AppImages'.":                    "The list does not exist. First use 'Collect AppImages'.",
		"No se encontraron AppImages.":                                                  "No AppImages were found.",
		"Seleccioná las AppImages que querés desinstalar:":                              "Select the AppImages you want to uninstall:",
		"Desinstalar seleccionadas":                                                     "Uninstall selected",
		"Se eliminarán %d AppImages seleccionadas. ¿Continuar?":                         "%d selected AppImages will be deleted. Continue?",
		"Desinstalación finalizada. Espacio recuperado: ":                               "Uninstall complete. Space recovered: ",
		"Algunos elementos no pudieron eliminarse.":                                     "Some items could not be deleted.",
		"Skel":                                 "Skel",
		"ISO clonada":                          "Cloned ISO",
		"ISO del sistema":                      "System ISO",
		"Iniciando análisis...":                "Starting analysis...",
		"Cancelando análisis...":               "Cancelling analysis...",
		"Aplicaciones desinstaladas":           "Uninstalled applications",
		"Archivos antiguos dentro del usuario": "Old files inside the user directory",
		"Proceder":                             "Proceed",
		"No se encontraron aplicaciones desinstaladas antiguas.": "No old uninstalled applications were found.",
		"No se encontraron carpetas del usuario antiguas.":       "No old user folders were found.",
		"Limpieza finalizada. Espacio recuperado: ":              "Cleanup complete. Recovered space: ",
		"No hay elementos seleccionados.":                        "No items selected.",
		"Confirmar limpieza":                                     "Confirm cleanup",
		"Se eliminarán %d elementos seleccionados. ¿Continuar?":  "%d selected items will be deleted. Continue?",
		"Generando ISO...":                                       "Building ISO...", "Tiempo de procesamiento: %s": "Processing time: %s", "Tiempo de procesamiento: %s    |    Tamaño de la ISO: %s": "Processing time: %s    |    ISO size: %s", "Copiando: %.1f%%  •  %s / %s": "Copying: %.1f%%  •  %s / %s", "Calamares (interfaz gráfica)": "Calamares (graphical interface)", "Krill (terminal interactiva)": "Krill (interactive terminal)", "Abrir gestor de particiones": "Open partition manager", "Gestor de particiones": "Partition manager", "No hay gestor de particiones instalado.": "No partition manager is installed.", "No se pudo abrir el gestor de particiones": "Could not open the partition manager", "El gestor de particiones finalizó con un error": "The partition manager exited with an error", "Calamares terminó con un error.": "Calamares exited with an error.", "Revisá el registro /var/log/calamares-install.log para ver el detalle.": "Check /var/log/calamares-install.log for details.", "Instalación Live": "Live installation", "No existe ": "Does not exist: ", ". Primero recopilá las listas.": ". First collect the lists.", "No se pudo iniciar: ": "Could not start: ", "AUR sólo está disponible en Arch": "AUR is only available on Arch", "Chaotic-AUR sólo está disponible en Arch": "Chaotic-AUR is only available on Arch", "Flatpak no está instalado": "Flatpak is not installed", "No se encontró yay": "yay was not found", "No se encontró una terminal gráfica para ejecutar %s": "No graphical terminal was found to run %s",
	},
	"pt": {
		"Instalar/Actualizar Penguins Eggs":                                             "Instalar/Atualizar Penguins Eggs",
		"Se descargará y ejecutará el instalador oficial de Penguins Eggs. ¿Continuar?": "O instalador oficial do Penguins Eggs será baixado e executado. Continuar?",
		"El proceso de instalación/actualización finalizó.":                             "O processo de instalação/atualização foi concluído.",
		"Aplicaciones desinstaladas":                                                    "Aplicativos desinstalados",
		"Depurar archivos de carpetas del usuario":                                      "Limpar arquivos das pastas do usuário",
		"Elegí qué proceso ejecutar:":                                                   "Escolha qual processo executar:",
		"Seleccioná una opción antes de continuar.":                                     "Selecione uma opção antes de continuar.",
		"No hay carpetas visibles del usuario.":                                         "Não há pastas visíveis do usuário.",
		"Elegí las carpetas que querés inspeccionar:":                                   "Escolha as pastas que deseja examinar:",
		"No hay carpetas seleccionadas.":                                                "Nenhuma pasta selecionada.",
		"Buscando archivos antiguos...":                                                 "Procurando arquivos antigos...",
		"No se encontraron archivos antiguos en las carpetas seleccionadas.":            "Nenhum arquivo antigo foi encontrado nas pastas selecionadas.",
		"Archivos antiguos de las carpetas seleccionadas:":                              "Arquivos antigos das pastas selecionadas:",
		"No hay archivos seleccionados.":                                                "Nenhum arquivo selecionado.",
		"Se eliminarán %d archivos antiguos. ¿Continuar?":                               "%d arquivos antigos serão excluídos. Continuar?",
		"Espacio recuperable: ":                                                         "Espaço recuperável: ",
		"Aplicaciones AppImage del usuario":                                             "Aplicativos AppImage do usuário",
		"Recopilar AppImages":                                                           "Coletar AppImages",
		"Se encontraron %d AppImages.":                                                  "Foram encontradas %d AppImages.",
		"Desinstalar AppImages":                                                         "Desinstalar AppImages",
		"Abrir carpeta del usuario":                                                     "Abrir pasta do usuário",
		"No existe la lista. Primero utilizá 'Recopilar AppImages'.":                    "A lista não existe. Primeiro use 'Coletar AppImages'.",
		"No se encontraron AppImages.":                                                  "Nenhuma AppImage foi encontrada.",
		"Seleccioná las AppImages que querés desinstalar:":                              "Selecione as AppImages que deseja desinstalar:",
		"Desinstalar seleccionadas":                                                     "Desinstalar selecionadas",
		"Se eliminarán %d AppImages seleccionadas. ¿Continuar?":                         "%d AppImages selecionadas serão excluídas. Continuar?",
		"Desinstalación finalizada. Espacio recuperado: ":                               "Desinstalação concluída. Espaço recuperado: ",
		"Algunos elementos no pudieron eliminarse.":                                     "Alguns itens não puderam ser excluídos.",
		"Skel":                                 "Skel",
		"ISO clonada":                          "ISO clonada",
		"ISO del sistema":                      "ISO do sistema",
		"Iniciando análisis...":                "Iniciando análise...",
		"Cancelando análisis...":               "Cancelando análise...",
		"Archivos antiguos dentro del usuario": "Arquivos antigos dentro da pasta do usuário",
		"Proceder":                             "Prosseguir",
		"No se encontraron aplicaciones desinstaladas antiguas.": "Nenhum aplicativo desinstalado antigo foi encontrado.",
		"No se encontraron carpetas del usuario antiguas.":       "Nenhuma pasta antiga do usuário foi encontrada.",
		"Limpieza finalizada. Espacio recuperado: ":              "Limpeza concluída. Espaço recuperado: ",
		"No hay elementos seleccionados.":                        "Nenhum item selecionado.",
		"Confirmar limpieza":                                     "Confirmar limpeza",
		"Se eliminarán %d elementos seleccionados. ¿Continuar?":  "%d itens selecionados serão excluídos. Continuar?",
		"Generando ISO...":                                       "Gerando ISO...", "Tiempo de procesamiento: %s": "Tempo de processamento: %s", "Tiempo de procesamiento: %s    |    Tamaño de la ISO: %s": "Tempo de processamento: %s    |    Tamanho da ISO: %s", "Copiando: %.1f%%  •  %s / %s": "Copiando: %.1f%%  •  %s / %s", "Calamares (interfaz gráfica)": "Calamares (interface gráfica)", "Krill (terminal interactiva)": "Krill (terminal interativa)", "Abrir gestor de particiones": "Abrir gerenciador de partições", "Gestor de particiones": "Gerenciador de partições", "No hay gestor de particiones instalado.": "Não há gerenciador de partições instalado.", "No se pudo abrir el gestor de particiones": "Não foi possível abrir o gerenciador de partições", "El gestor de particiones finalizó con un error": "O gerenciador de partições foi encerrado com erro", "Calamares terminó con un error.": "O Calamares terminou com um erro.", "Revisá el registro /var/log/calamares-install.log para ver el detalle.": "Consulte /var/log/calamares-install.log para ver os detalhes.", "Instalación Live": "Instalação Live", "No existe ": "Não existe ", ". Primeiro colete as listas.": ". Primeiro colete as listas.", "No se pudo iniciar: ": "Não foi possível iniciar: ", "AUR sólo está disponible en Arch": "AUR está disponível apenas no Arch", "Chaotic-AUR sólo está disponible en Arch": "Chaotic-AUR está disponível apenas no Arch", "Flatpak no está instalado": "Flatpak não está instalado", "No se encontró yay": "yay não foi encontrado", "No se encontró una terminal gráfica para ejecutar %s": "Nenhum terminal gráfico foi encontrado para executar %s",
	},
	"it": {
		"Instalar/Actualizar Penguins Eggs":                                             "Installa/Aggiorna Penguins Eggs",
		"Se descargará y ejecutará el instalador oficial de Penguins Eggs. ¿Continuar?": "Il programma di installazione ufficiale di Penguins Eggs verrà scaricato ed eseguito. Continuare?",
		"El proceso de instalación/actualización finalizó.":                             "Il processo di installazione/aggiornamento è terminato.",
		"Aplicaciones desinstaladas":                                                    "Applicazioni disinstallate",
		"Depurar archivos de carpetas del usuario":                                      "Pulisci i file nelle cartelle utente",
		"Elegí qué proceso ejecutar:":                                                   "Scegli quale processo eseguire:",
		"Seleccioná una opción antes de continuar.":                                     "Seleziona un'opzione prima di continuare.",
		"No hay carpetas visibles del usuario.":                                         "Non ci sono cartelle utente visibili.",
		"Elegí las carpetas que querés inspeccionar:":                                   "Scegli le cartelle da analizzare:",
		"No hay carpetas seleccionadas.":                                                "Nessuna cartella selezionata.",
		"Buscando archivos antiguos...":                                                 "Ricerca dei file obsoleti...",
		"No se encontraron archivos antiguos en las carpetas seleccionadas.":            "Nessun file obsoleto trovato nelle cartelle selezionate.",
		"Archivos antiguos de las carpetas seleccionadas:":                              "File obsoleti nelle cartelle selezionate:",
		"No hay archivos seleccionados.":                                                "Nessun file selezionato.",
		"Se eliminarán %d archivos antiguos. ¿Continuar?":                               "%d file obsoleti verranno eliminati. Continuare?",
		"Espacio recuperable: ":                                                         "Spazio recuperabile: ",
		"Aplicaciones AppImage del usuario":                                             "Applicazioni AppImage dell'utente",
		"Recopilar AppImages":                                                           "Raccogli AppImage",
		"Se encontraron %d AppImages.":                                                  "Sono state trovate %d AppImage.",
		"Desinstalar AppImages":                                                         "Disinstalla AppImage",
		"Abrir carpeta del usuario":                                                     "Apri cartella utente",
		"No existe la lista. Primero utilizá 'Recopilar AppImages'.":                    "L'elenco non esiste. Usa prima 'Raccogli AppImage'.",
		"No se encontraron AppImages.":                                                  "Nessuna AppImage trovata.",
		"Seleccioná las AppImages que querés desinstalar:":                              "Seleziona le AppImage da disinstallare:",
		"Desinstalar seleccionadas":                                                     "Disinstalla selezionate",
		"Se eliminarán %d AppImages seleccionadas. ¿Continuar?":                         "%d AppImage selezionate verranno eliminate. Continuare?",
		"Desinstalación finalizada. Espacio recuperado: ":                               "Disinstallazione completata. Spazio recuperato: ",
		"Algunos elementos no pudieron eliminarse.":                                     "Alcuni elementi non possono essere eliminati.",
		"Skel":                                 "Skel",
		"ISO clonada":                          "ISO clonata",
		"ISO del sistema":                      "ISO di sistema",
		"Iniciando análisis...":                "Avvio dell'analisi...",
		"Cancelando análisis...":               "Annullamento dell'analisi...",
		"Archivos antiguos dentro del usuario": "File obsoleti nella cartella utente",
		"Proceder":                             "Procedi",
		"No se encontraron aplicaciones desinstaladas antiguas.": "Nessuna applicazione disinstallata obsoleta trovata.",
		"No se encontraron carpetas del usuario antiguas.":       "Nessuna cartella utente obsoleta trovata.",
		"Limpieza finalizada. Espacio recuperado: ":              "Pulizia completata. Spazio recuperato: ",
		"No hay elementos seleccionados.":                        "Nessun elemento selezionato.",
		"Confirmar limpieza":                                     "Conferma pulizia",
		"Se eliminarán %d elementos seleccionados. ¿Continuar?":  "%d elementi selezionati verranno eliminati. Continuare?",
		"Generando ISO...":                                       "Creazione ISO...", "Tiempo de procesamiento: %s": "Tempo di elaborazione: %s", "Tiempo de procesamiento: %s    |    Tamaño de la ISO: %s": "Tempo di elaborazione: %s    |    Dimensione ISO: %s", "Copiando: %.1f%%  •  %s / %s": "Copia: %.1f%%  •  %s / %s", "Calamares (interfaz gráfica)": "Calamares (interfaccia grafica)", "Krill (terminal interactiva)": "Krill (terminale interattivo)", "Abrir gestor de particiones": "Apri gestore partizioni", "Gestor de particiones": "Gestore partizioni", "No hay gestor de particiones instalado.": "Nessun gestore di partizioni installato.", "No se pudo abrir el gestor de particiones": "Impossibile aprire il gestore di partizioni", "El gestor de particiones finalizó con un error": "Il gestore di partizioni è terminato con un errore", "Calamares terminó con un error.": "Calamares è terminato con un errore.", "Revisá el registro /var/log/calamares-install.log para ver el detalle.": "Consulta /var/log/calamares-install.log per i dettagli.", "Instalación Live": "Installazione Live", "No existe ": "Non esiste ", ". Primero recopilá las listas.": ". Raccogli prima gli elenchi.", "No se pudo iniciar: ": "Impossibile avviare: ", "AUR sólo está disponible en Arch": "AUR è disponibile solo su Arch", "Chaotic-AUR sólo está disponible en Arch": "Chaotic-AUR è disponibile solo su Arch", "Flatpak no está instalado": "Flatpak non è installato", "No se encontró yay": "yay non è stato trovato", "No se encontró una terminal gráfica para ejecutar %s": "Non è stato trovato un terminale grafico per eseguire %s",
	},
}
