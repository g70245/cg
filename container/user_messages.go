package container

import (
	"errors"
	"fmt"
	"strconv"

	"fyne.io/fyne/v2/dialog"
)

const (
	ALERT_MUSIC_SELECTION_ERROR        = "Could not select an alert music file."
	ALERT_MUSIC_INITIALIZATION_ERROR   = "Could not initialize alert music. Make sure the selected file is a valid MP3 and that an audio output device is available."
	GAME_FOLDER_SELECTION_ERROR        = "Could not select the game folder."
	ACTION_CONFIG_SELECTION_ERROR      = "Could not select an action configuration file."
	ACTION_CONFIG_LOAD_ERROR           = "Could not load the selected action configuration. Make sure it is a valid .ac file."
	ACTION_CONFIG_DESTINATION_ERROR    = "Could not choose where to save the action configuration."
	ACTION_CONFIG_SAVE_ERROR           = "Could not save the action configuration file."
	ALERT_MUSIC_SETUP_REMINDER         = "Select alert music."
	LOG_ACCESS_SETUP_REMINDER          = "Select a game folder."
	ALERT_MUSIC_AND_LOG_SETUP_REMINDER = "Select alert music.\nSelect a game folder."
	INVALID_ACTION_ID_ERROR            = "Enter a valid action ID."
	NO_AVAILABLE_ACTION_ID_ERROR       = "No valid action ID is available."
)

func showErrorMessage(message string) {
	dialog.NewError(errors.New(message), window).Show()
}

func setupReminderMessage(alertMusicMissing, logAccessMissing bool) string {
	switch {
	case alertMusicMissing && logAccessMissing:
		return ALERT_MUSIC_AND_LOG_SETUP_REMINDER
	case alertMusicMissing:
		return ALERT_MUSIC_SETUP_REMINDER
	case logAccessMissing:
		return LOG_ACCESS_SETUP_REMINDER
	default:
		return ""
	}
}

func validateActionID(value string, maximum int) error {
	if maximum < 1 {
		return errors.New(NO_AVAILABLE_ACTION_ID_ERROR)
	}

	actionID, err := strconv.Atoi(value)
	if err != nil {
		return errors.New(INVALID_ACTION_ID_ERROR)
	}
	if actionID < 1 || actionID > maximum {
		return fmt.Errorf("Action ID must be between 1 and %d.", maximum)
	}
	return nil
}
