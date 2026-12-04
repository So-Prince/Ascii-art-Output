# ASCII Art Output

A Go command-line exercise focused on writing generated ASCII-art output to a text file.

## Intended usage
The exercise specification defines an output option:
    go run . --output=result.txt "something" standard

The output flag specifies the destination file. The program is also intended to support the standard text/banner arguments described in the exercise.

## Repository contents
- main.go — Go program entry point.
- banner/ — banner/font resources used by the program.
- standard.txt, shadow.txt, thinkertoy.txt — text-art resources.

## Requirements
- Go installed.

    go version

## Run
    go run .

For exact supported flags and argument validation, check the current implementation in main.go.

## Concepts practised
- File creation and writing
- Command-line flags
- Reading resource files
- String formatting
- Error handling

## Author
Prince Ofuru Solomon — https://github.com/So-Prince

*Exercise documentation; verify the current CLI contract in the source before use.*