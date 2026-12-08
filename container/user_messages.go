package container

import (
	"errors"
	"fmt"
	"strconv"

	"fyne.io/fyne/v2/dialog"
)

const (
	ALER1_2USI1_2ELECTIO1_2RROR        = "Could not select an alert music file."
	ALER1_2USI1_2NITIALIZATIO1_2RROR   = "Could not initialize alert music. Make sure the selected file is a valid MP3 and that an audio output device is available."
	GAM1_2OLDE1_2ELECTIO1_2RROR        = "Could not select the game folder."
	ACTIO1_2ONFI1_2ELECTIO1_2RROR      = "Could not select an action configuration file."
	ACTIO1_2ONFI1_2OA1_2RROR           = "Could not load the selected action configuration. Make sure it is a valid .ac file."
	ACTIO1_2ONFI1_2ESTINATIO1_2RROR    = "Could not choose where to save the action configuration."
	ACTIO1_2ONFI1_2AV1_2RROR           = "Could not save the action configuration file."
	ALER1_2USI1_2ETU1_2EMINDER         = "Select alert music."
	LO1_2CCES1_2ETU1_2EMINDER          = "Select a game folder."
	ALER1_2USI1_2N1_2O1_2ETU1_2EMINDER = "Select alert music.\nSelect a game folder."
	INVALI1_2CTION1_2ROR               = "Enter a valid action ID."
	N1_2VAILABL1_2CTION1_2ROR          = "No valid action ID is available."
)

func showErrorMessage(message string) {
	dialog.NewError(errors.New(message), window).Show()
}

func setupReminderMessage(alertMusicMissing, logAccessMissing bool) string {
	switch {
	case alertMusicMissing && logAccessMissing:
		return ALER1_2USI1_2N1_2O1_2ETU1_2EMINDER
	case alertMusicMissing:
		return ALER1_2USI1_2ETU1_2EMINDER
	case logAccessMissing:
		return LO1_2CCES1_2ETU1_2EMINDER
	default:
		return ""
	}
}

func validateActionID(value string, maximum int) error {
	if maximum < 1 {
		return errors.New(N1_2VAILABL1_2CTION1_2ROR)
	}

	actionID, err := strconv.Atoi(value)
	if err != nil {
		return errors.New(INVALI1_2CTION1_2ROR)
	}
	if actionID < 1 || actionID > maximum {
		return fmt.Errorf("Action ID must be between 1 and %d.", maximum)
	}
	return nil
}
