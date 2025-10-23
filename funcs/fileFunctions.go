package funcs

import (
	"errors"
	"os"
)

func FileExists(path string)( bool , error) {
	// function checks if the file exists or not 
	_, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err , os.ErrNotExist){
			// return false if the error is of type os.ErrNotExist
			return false , nil
		}
		// any other type of error will be returned with a false
		return false , err
	}
	return true , nil
} 

func CreateFile(path string) error {
	ff , _ := FileExists(path)
	if ff {
		return errors.New("file already exists")
	}
	file , err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return nil
}