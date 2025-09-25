// jnml@e5-1650:~/src/modernc.org/qbecc/lib/tmp/quickjs/gobi0$ qjs bug.js # gcc
// Thu Jan 01 1970 01:00:00 GMT+0100 1970-01-01T00:00:00.000Z 0 0
// Thu Jan 01 1970 00:59:59 GMT+0100 1969-12-31T23:59:59.999Z -1 -1
// jnml@e5-1650:~/src/modernc.org/qbecc/lib/tmp/quickjs/gobi0$ ../qjs bug.js # qbecc
// 1970-01-01T00:00:00.000Z 1970-01-01T00:00:00.000Z 0 -0
// 1969-12-31T23:59:59.999Z 1969-12-31T23:59:59.999Z -1 -1
// jnml@e5-1650:~/src/modernc.org/qbecc/lib/tmp/quickjs/gobi0$ 
// jnml@e5-1650:~/src/modernc.org/qbecc/lib/tmp/quickjs/gobi0$ ./gobi0 bug.js # qbecc/GOABI0
// 1970-01-01T00:00:00.000Z 1970-01-01T00:00:00.000Z 0 -0
// 1970-02-19T17:02:47.295Z 1970-02-19T17:02:47.295Z 4294967295 -1
// Date.parse error for -1

function date_parse(n) {
    var x0 = 0, dx = 0;
    var j;
    for(j = 0; j < n; j++) {
        var x1 = x0 - x0 % 1000;
        var x2 = -x0;
        var d2 = new Date(x2);
        console.log(d2, d2.toISOString(), Date.parse(d2.toISOString()), x2);
        if (Date.parse(d2.toISOString()) != x2) {
            console.log("Date.parse error for " + x2);
        }
        dx = (dx * 1.1 + 1) >> 0;
        x0 = (x0 + dx) % 8.64e15;
    }
}

date_parse(2);
