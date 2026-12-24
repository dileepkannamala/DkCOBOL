       IDENTIFICATION DIVISION.
       PROGRAM-ID. TEST6.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
          SELECT INFILE ASSIGN TO "data.txt"
             ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD INFILE.
       01 IN-REC PIC X(20).
       WORKING-STORAGE SECTION.
       01 C PIC 9(3) VALUE 0.
       PROCEDURE DIVISION.
           OPEN INPUT INFILE.
           PERFORM UNTIL C = 99
              READ INFILE
                 AT END MOVE 99 TO C
                 NOT AT END
                    DISPLAY "READ " IN-REC
                    ADD 1 TO C
              END-READ
           END-PERFORM.
           CLOSE INFILE.
           DISPLAY "TOTAL " C.
           STOP RUN.
