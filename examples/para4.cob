       IDENTIFICATION DIVISION.
       PROGRAM-ID. PARAFALL.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 A PIC 9 VALUE 0.
       01 B PIC 9 VALUE 0.
       PROCEDURE DIVISION.
       TOP-PARA.
           DISPLAY "TOP".
           ADD 1 TO A.
       MID-PARA.
           DISPLAY "MID".
           ADD 1 TO B.
       BOTTOM-PARA.
           DISPLAY "BOTTOM A=" A " B=" B.
           STOP RUN.
