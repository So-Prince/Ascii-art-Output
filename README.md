# ASCII Art Output

A Go command-line exercise focused on writing generated ASCII-art output to a text file.

## Intended usage
The exercise specification defines an output option:

    go run main.go --output=result.txt "something" standard

The output flag specifies the destination file. The program also uses banner resources from the `banner/` directory.

## Repository contents
- `main.go` — Go program entry point and output logic.
- `banner/` — banner/font resources used by the program.
- `standard.txt`, `shadow.txt`, `thinkertoy.txt` — text-art resources stored in the banner directory.

## Requirements
- Go installed.
- Run the program from the repository root so relative banner paths resolve.

## Run
    go run main.go --output=result.txt "something" standard

Check `main.go` for the exact argument order and supported flags.

## Concepts practised
- File creation and writing
- Command-line flags
- Reading resource files
- String formatting
- Error handling

## Author
Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince)

*Exercise documentation; verify the current CLI contract in the source before use.*