       IDENTIFICATION DIVISION.
       PROGRAM-ID. TEST9.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 DBH      PIC 9(9) COMP VALUE 0.
       01 ST       PIC S9(4) COMP VALUE 1.
       01 NM       PIC X(20).
       01 AG       PIC 9(4) VALUE 0.
       01 IN-NAME  PIC X(10).
       01 IN-AGE   PIC 9(3).
       01 ERR      PIC X(80).
       PROCEDURE DIVISION.
           DB-OPEN "test.db" INTO DBH.
           DB-EXEC DBH "CREATE TABLE IF NOT EXISTS people (name TEXT, age INTEGER)".
           DB-EXEC DBH "DELETE FROM people".
           MOVE "Dave" TO IN-NAME.
           MOVE 55 TO IN-AGE.
           DB-EXEC DBH "INSERT INTO people (name, age) VALUES (?, ?)" USING IN-NAME IN-AGE.
           MOVE "Erin" TO IN-NAME.
           MOVE 22 TO IN-AGE.
           DB-EXEC DBH "INSERT INTO people (name, age) VALUES (?, ?)" USING IN-NAME IN-AGE.
           EXEC SQL INSERT INTO people VALUES ('Frank', 33) END-EXEC.
           DB-SELECT DBH "SELECT name, age FROM people WHERE age > ? ORDER BY age"
              INTO NM AG USING IN-AGE WITH STATUS ST.
           DISPLAY "FIRST AGE>22: " NM " " AG " ST=" ST.
           DB-ERROR INTO ERR.
           DISPLAY "LASTERR=[" ERR "]".
           DB-CLOSE DBH.
           STOP RUN.
