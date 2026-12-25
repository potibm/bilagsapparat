import type { TranslationMessages } from "react-admin";

// React-admin's own texts in German, translated from ra-language-english of the installed version (5.15).
// Kept here instead of a community package, which tends to lag behind new react-admin keys.
export const raGerman: TranslationMessages = {
  ra: {
    action: {
      add_filter: "Filter hinzufügen",
      add: "Hinzufügen",
      back: "Zurück",
      bulk_actions:
        "1 Eintrag ausgewählt |||| %{smart_count} Einträge ausgewählt",
      cancel: "Abbrechen",
      clear_array_input: "Liste leeren",
      clear_input_value: "Eingabe löschen",
      clone: "Duplizieren",
      confirm: "Bestätigen",
      create: "Anlegen",
      create_item: "%{item} anlegen",
      delete: "Löschen",
      edit: "Bearbeiten",
      export: "Exportieren",
      list: "Liste",
      refresh: "Aktualisieren",
      remove_filter: "Filter entfernen",
      remove_all_filters: "Alle Filter entfernen",
      remove: "Entfernen",
      reset: "Zurücksetzen",
      save: "Speichern",
      search: "Suchen",
      search_columns: "Spalten durchsuchen",
      select_all: "Alle auswählen",
      select_all_button: "Alle auswählen",
      select_row: "Zeile auswählen",
      show: "Anzeigen",
      sort: "Sortieren",
      undo: "Rückgängig",
      unselect: "Auswahl aufheben",
      expand: "Aufklappen",
      close: "Schließen",
      open_menu: "Menü öffnen",
      close_menu: "Menü schließen",
      update: "Aktualisieren",
      move_up: "Nach oben",
      move_down: "Nach unten",
      open: "Öffnen",
      toggle_theme: "Hell/Dunkel umschalten",
      select_columns: "Spalten",
      update_application: "Anwendung neu laden",
    },
    boolean: {
      true: "Ja",
      false: "Nein",
      null: " ",
    },
    page: {
      create: "%{name} anlegen",
      dashboard: "Übersicht",
      edit: "%{name} %{recordRepresentation}",
      error: "Etwas ist schiefgelaufen",
      list: "%{name}",
      loading: "Lädt",
      not_found: "Nicht gefunden",
      show: "%{name} %{recordRepresentation}",
      empty: "Noch keine %{name}.",
      invite: "Möchtest du einen Eintrag anlegen?",
      access_denied: "Zugriff verweigert",
      authentication_error: "Anmeldefehler",
    },
    input: {
      file: {
        upload_several:
          "Dateien hierher ziehen oder klicken, um eine auszuwählen.",
        upload_single: "Datei hierher ziehen oder klicken, um sie auszuwählen.",
      },
      image: {
        upload_several:
          "Bilder hierher ziehen oder klicken, um eines auszuwählen.",
        upload_single: "Bild hierher ziehen oder klicken, um es auszuwählen.",
      },
      references: {
        all_missing: "Die verknüpften Daten wurden nicht gefunden.",
        many_missing:
          "Mindestens einer der verknüpften Einträge ist nicht mehr verfügbar.",
        single_missing: "Der verknüpfte Eintrag ist nicht mehr verfügbar.",
      },
      password: {
        toggle_visible: "Passwort verbergen",
        toggle_hidden: "Passwort anzeigen",
      },
    },
    message: {
      about: "Über",
      access_denied: "Du hast keine Berechtigung für diese Seite",
      are_you_sure: "Bist du sicher?",
      authentication_error:
        "Der Anmeldeserver hat einen Fehler gemeldet, deine Zugangsdaten konnten nicht geprüft werden.",
      auth_error: "Beim Prüfen des Anmeldetokens ist ein Fehler aufgetreten.",
      bulk_delete_content:
        "Möchtest du %{name} wirklich löschen? |||| Möchtest du diese %{smart_count} Einträge wirklich löschen?",
      bulk_delete_title: "%{name} löschen |||| %{smart_count} %{name} löschen",
      bulk_update_content:
        "Möchtest du %{name} %{recordRepresentation} wirklich ändern? |||| Möchtest du diese %{smart_count} Einträge wirklich ändern?",
      bulk_update_title:
        "%{name} %{recordRepresentation} ändern |||| %{smart_count} %{name} ändern",
      clear_array_input: "Möchtest du die ganze Liste wirklich leeren?",
      delete_content: "Möchtest du %{name} wirklich löschen?",
      delete_title: "%{name} %{recordRepresentation} löschen",
      details: "Details",
      error:
        "Im Browser ist ein Fehler aufgetreten, die Anfrage konnte nicht abgeschlossen werden.",
      invalid_form: "Das Formular ist nicht gültig. Bitte prüfe die Fehler.",
      loading: "Bitte warten",
      no: "Nein",
      not_found:
        "Entweder ist die Adresse falsch, oder du bist einem ungültigen Link gefolgt.",
      select_all_limit_reached:
        "Es gibt zu viele Einträge, um alle auszuwählen. Nur die ersten %{max} wurden ausgewählt.",
      unsaved_changes:
        "Einige Änderungen wurden nicht gespeichert. Möchtest du sie wirklich verwerfen?",
      yes: "Ja",
      placeholder_data_warning:
        "Netzwerkproblem: Die Daten konnten nicht aktualisiert werden.",
    },
    navigation: {
      clear_filters: "Filter zurücksetzen",
      no_filtered_results: "Keine %{name} mit den aktuellen Filtern gefunden.",
      no_results: "Keine %{name} gefunden",
      no_more_results:
        "Die Seite %{page} gibt es nicht. Versuch die vorherige Seite.",
      page_out_of_boundaries: "Die Seite %{page} gibt es nicht",
      page_out_from_end: "Das ist die letzte Seite",
      page_out_from_begin: "Das ist die erste Seite",
      page_range_info: "%{offsetBegin}–%{offsetEnd} von %{total}",
      partial_page_range_info:
        "%{offsetBegin}–%{offsetEnd} von mehr als %{offsetEnd}",
      current_page: "Seite %{page}",
      page: "Zu Seite %{page}",
      first: "Zur ersten Seite",
      last: "Zur letzten Seite",
      next: "Zur nächsten Seite",
      previous: "Zur vorherigen Seite",
      page_rows_per_page: "Zeilen pro Seite:",
      skip_nav: "Zum Inhalt springen",
    },
    sort: {
      sort_by: "Sortiert nach %{field_lower_first} %{order}",
      ASC: "aufsteigend",
      DESC: "absteigend",
    },
    auth: {
      auth_check_error: "Bitte melde dich an, um fortzufahren",
      user_menu: "Profil",
      username: "Benutzername",
      password: "Passwort",
      email: "E-Mail",
      sign_in: "Anmelden",
      sign_in_error: "Anmeldung fehlgeschlagen, bitte versuch es noch einmal",
      logout: "Abmelden",
    },
    notification: {
      updated: "Eintrag geändert |||| %{smart_count} Einträge geändert",
      created: "Eintrag angelegt",
      deleted: "Eintrag gelöscht |||| %{smart_count} Einträge gelöscht",
      bad_item: "Ungültiger Eintrag",
      item_doesnt_exist: "Den Eintrag gibt es nicht",
      http_error: "Fehler bei der Verbindung zum Server",
      data_provider_error:
        "Fehler im dataProvider. Details stehen in der Konsole.",
      i18n_error:
        "Die Übersetzungen für diese Sprache konnten nicht geladen werden",
      canceled: "Aktion abgebrochen",
      logged_out: "Deine Sitzung ist abgelaufen, bitte melde dich neu an.",
      not_authorized: "Du hast keinen Zugriff auf diesen Bereich.",
      application_update_available: "Eine neue Version ist verfügbar.",
      offline: "Keine Verbindung. Die Daten konnten nicht geladen werden.",
    },
    validation: {
      required: "Pflichtfeld",
      minLength: "Mindestens %{min} Zeichen",
      maxLength: "Höchstens %{max} Zeichen",
      minValue: "Mindestens %{min}",
      maxValue: "Höchstens %{max}",
      number: "Muss eine Zahl sein",
      email: "Muss eine gültige E-Mail-Adresse sein",
      oneOf: "Muss einer dieser Werte sein: %{options}",
      regex: "Muss dem Format entsprechen (regulärer Ausdruck): %{pattern}",
      unique: "Muss eindeutig sein",
    },
    saved_queries: {
      label: "Gespeicherte Abfragen",
      query_name: "Name der Abfrage",
      new_label: "Aktuelle Abfrage speichern …",
      new_dialog_title: "Aktuelle Abfrage speichern als",
      remove_label: "Gespeicherte Abfrage entfernen",
      remove_label_with_name: "Abfrage „%{name}“ entfernen",
      remove_dialog_title: "Gespeicherte Abfrage entfernen?",
      remove_message:
        "Möchtest du diese Abfrage wirklich aus deinen gespeicherten Abfragen entfernen?",
      help: "Liste filtern und die Abfrage für später speichern",
    },
    guesser: {
      empty: {
        title: "Keine Daten",
        message: "Bitte prüfe den dataProvider",
      },
    },
    configurable: {
      customize: "Anpassen",
      configureMode: "Diese Seite anpassen",
      inspector: {
        title: "Inspektor",
        content: "Fahr über die Elemente der Oberfläche, um sie anzupassen",
        reset: "Einstellungen zurücksetzen",
        hideAll: "Alle ausblenden",
        showAll: "Alle einblenden",
      },
      Datagrid: {
        title: "Tabelle",
        unlabeled: "Spalte ohne Titel #%{column}",
      },
      SimpleForm: {
        title: "Formular",
        unlabeled: "Feld ohne Titel #%{input}",
      },
      SimpleList: {
        title: "Liste",
        primaryText: "Haupttext",
        secondaryText: "Zweiter Text",
        tertiaryText: "Dritter Text",
      },
    },
  },
};
