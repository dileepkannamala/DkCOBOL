identification division.
program-id. parafree.
data division.
working-storage section.
01 counter pic 9(3) value 0.
procedure division.
main-logic.
    perform greet
    perform count-up 3 times
    display "counter=" counter
    stop run.
greet.
    display "hello from greet".
count-up.
    add 1 to counter.
