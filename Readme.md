ART-DECODER README

art-decoder is a Go command-line tool that decodes and encodes text-based (ASCII) art using a compact repetition format. It was designed for artists who want to generate large ASCII artworks quickly, without manually typing repeated characters.

PROJECT STRUCTURE
The project contains a single file: main.go. All the functionality is implemented in this file.

CODE EXPLANATION

Import statements:
The code imports five packages:

errors: used to create custom error messages

fmt: used for printing output to the terminal

os: used for reading command-line arguments and files

strconv: used to convert strings to integers

strings: used for string manipulation functions

Main function:
The main function begins by checking if the number of command-line arguments is less than 2. If so, it prints "Error" and exits. This ensures that at least one argument is provided.

Flag and input initialization:
The program initializes the following variables:

mode: a string set to "decode" by default, indicating the default mode

fromFile: a boolean flag to determine if input should be read from a file, initially false

multiLine: a boolean flag to enable multi-line processing, initially false

input: a string to hold the input text or filename

Parsing command-line arguments:
The program loops through all arguments provided. It checks for the following flags:

"-e": sets mode to "encode"

"-f": sets fromFile to true

"-m": sets multiLine to true
Any argument that does not match these flags is stored in the input variable.

Input validation:
If the input variable is empty after parsing flags, the program prints "Error" and exits.

Reading input:
If the fromFile flag is true, the program reads the contents of the file specified in input. If there is an error reading the file, it prints "Error" and exits. If fromFile is false, the program uses the input string directly.

Multi-line processing:
If multiLine is false, the program only processes the first line of the input by splitting it at the first newline. This ensures default single-line behavior.

Encode or decode:
The program checks the mode variable. If mode is "encode", it calls the encode function with the input data. If mode is "decode", it calls the decode function. If decode returns an error, it prints "Error" and exits. The result is then printed to the terminal.

Decode function:
The decode function expands patterns of the form [NUMBER TEXT] into repeated text.

It creates a strings.Builder for efficient string concatenation.

It loops through the input string character by character.

If the current character is not '[', it is appended directly to the output.

If the character is '[', the function searches for the closing ']'. If none is found, it returns an "unbalanced brackets" error.

Inside the brackets, the function splits the string at the first space. The part before the space is treated as the repeat count, and the rest is the text to repeat. If there is no space or the text is empty, it returns an error.

The count string is converted to an integer using strconv.Atoi.

The text is repeated count times and appended to the result.

The loop continues until the end of the input.

The function returns the fully expanded string.

Encode function:
The encode function compresses repeated characters into the [NUMBER CHARACTER] format.

It uses a strings.Builder to build the output.

It iterates over the input string, counting consecutive repeated characters.

If the count is greater than 3, it writes [count character] to the output. Otherwise, it repeats the character count times.

It returns the compressed string.

FLAGS SUMMARY:

-e: encode mode

-f: read input from a file

-m: enable multi-line processing

ERROR HANDLING:
The program prints "Error" when:

Square brackets are unbalanced

There is no space between arguments in brackets

The first argument inside brackets is not a number

The second argument inside brackets is empty

Input file cannot be read

EXAMPLES:
Single-line decode:
Input: [5 #][5 -]-[5 #]
Output: #####------#####

Multi-line decode (with -m flag) from a file containing:
[3 A]
[3 B]
Output:
AAA
BBB

Encode example:
Input: AAAAABBB
Output: [5 A]BBB