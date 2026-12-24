       IDENTIFICATION DIVISION.
       PROGRAM-ID. PARATST.
       PROCEDURE DIVISION.
       MAIN-PARA.
           DISPLAY "IN MAIN".
           PERFORM SUB-PARA.
           PERFORM THIRD-PARA.
           STOP RUN.
       SUB-PARA.
           DISPLAY "IN SUB".
           EXIT.
       THIRD-PARA.
           DISPLAY "IN THIRD".
           EXIT.
