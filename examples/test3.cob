       IDENTIFICATION DIVISION.
       PROGRAM-ID. TEST3.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 S PIC X(20) VALUE "HELLO WORLD".
       01 N PIC 9(4) VALUE 0.
       01 U PIC X(10).
       01 V PIC X(10).
       01 WS-DATE.
          05 WS-Y PIC 9(4).
          05 WS-M PIC 9(2).
          05 WS-D PIC 9(2).
       01 WS-NUM REDEFINES WS-DATE PIC 9(8).
       01 K PIC 9(2) VALUE 0.
       PROCEDURE DIVISION.
           INSPECT S TALLYING N FOR ALL "L".
           DISPLAY "COUNT L = " N.
           UNSTRING S DELIMITED BY " " INTO U V.
           DISPLAY "U=[" U "]".
           DISPLAY "V=[" V "]".
           MOVE 20231126 TO WS-NUM.
           DISPLAY "Y=" WS-Y " M=" WS-M " D=" WS-D.
           PERFORM VARYING K FROM 1 BY 1 UNTIL K > 3
              DISPLAY "K=" K
           END-PERFORM.
           GO TO SKIP-PART.
           DISPLAY "SHOULD NOT PRINT".
       SKIP-PART.
           DISPLAY "DONE".
           STOP RUN.
