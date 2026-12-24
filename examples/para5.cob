       IDENTIFICATION DIVISION.
       PROGRAM-ID. PARAAFT.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 R PIC 9(4) VALUE 0.
       PROCEDURE DIVISION.
       0000-MAIN.
           PERFORM 1000-INIT
           PERFORM 2000-PROCESS
           DISPLAY "RESULT=" R
           STOP RUN.
       1000-INIT.
           MOVE 5 TO R.
       2000-PROCESS.
           COMPUTE R = R * R.
           EXIT.
