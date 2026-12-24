       IDENTIFICATION DIVISION.
       PROGRAM-ID. TEST8.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 WS-DB    PIC 9(9) COMP VALUE 0.
       01 WS-CUR   PIC 9(9) COMP VALUE 0.
       01 WS-ST    PIC S9(4) COMP VALUE 1.
       01 WS-NAME  PIC X(30).
       01 WS-AGE   PIC 9(4).
       01 WS-CNT   PIC 9(6) VALUE 0.
       01 WS-ERR   PIC X(60).
       PROCEDURE DIVISION.
           DB-OPEN "test.db" INTO WS-DB.
           DB-EXEC WS-DB "CREATE TABLE IF NOT EXISTS people (name TEXT, age INTEGER)".
           DB-EXEC WS-DB "DELETE FROM people".
           DB-EXEC WS-DB "INSERT INTO people VALUES ('Alice', 30)".
           DB-EXEC WS-DB "INSERT INTO people VALUES ('Bob', 25)".
           DB-EXEC WS-DB "INSERT INTO people VALUES ('Carol', 40)".
           DB-SELECT WS-DB "SELECT COUNT(*) FROM people" INTO WS-CNT WITH STATUS WS-ST.
           DISPLAY "ROWS = " WS-CNT.
           DB-CURSOR WS-DB "SELECT name, age FROM people ORDER BY age" INTO WS-CUR.
           PERFORM UNTIL WS-ST = 0
              DB-FETCH WS-CUR INTO WS-NAME WS-AGE WITH STATUS WS-ST
              IF WS-ST = 1
                 DISPLAY WS-NAME " is " WS-AGE
              END-IF
           END-PERFORM.
           DB-CLOSE-CURSOR WS-CUR.
           DB-CLOSE WS-DB.
           DISPLAY "DONE".
           STOP RUN.
