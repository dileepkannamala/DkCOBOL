       IDENTIFICATION DIVISION.
       PROGRAM-ID. TEST1.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 A PIC 9(4) VALUE 1234.
       01 B PIC 9(4) VALUE 567.
       01 C PIC 9(6) VALUE 0.
       01 D PIC S9(5)V99 VALUE 0.
       01 NAME PIC X(10) VALUE "COBOL".
       PROCEDURE DIVISION.
           ADD A B GIVING C.
           DISPLAY "A+B=" C.
           MULTIPLY A BY B GIVING C.
           DISPLAY "A*B=" C.
           DIVIDE A BY B GIVING C.
           DISPLAY "A/B=" C.
           COMPUTE D = A * 1.5.
           DISPLAY "A*1.5=" D.
           IF A > B
              DISPLAY "A GREATER"
           ELSE
              DISPLAY "B GREATER"
           END-IF.
           PERFORM VARYING A FROM 1 BY 1 UNTIL A > 5
              DISPLAY "ITER " A
           END-PERFORM.
           DISPLAY NAME.
           STOP RUN.
