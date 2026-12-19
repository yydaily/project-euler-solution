class Solver {
    static final long MOD = 1000000007;
    record Box(long x0, long x1, long y0, long y1) {}
    static final java.util.Map<Box, Long> memo = new java.util.HashMap<>();

    static long floor4(long x) {
        return x >= 0 ? x/4 : -((-x+3)/4);
    }

    static long rectangle(long x0, long x1, long y0, long y1) {
        if (x0 == 0 && x1 == 0 && y0 == 0 && y1 == 0) return 0;
        Box key = new Box(x0,x1,y0,y1);
        if (memo.containsKey(key)) return memo.get(key);
        long total = 0;
        for (int mask = 0; mask < 16; mask++) {
            int i = mask&1, j = (mask>>1)&1, k = (mask>>2)&1, l = mask>>3;
            // Four low digits contribute u+vi. The next place has weight -4.
            int u = i-j+2*l, v = j-2*k+2*l;
            long a = floor4(u-x1+3), b = floor4(u-x0);
            long c = floor4(v-y1+3), d = floor4(v-y0);
            if (a > b || c > d) continue;
            long size = (b-a+1)%MOD*((d-c+1)%MOD)%MOD;
            total += (i+j+k+l)*size+rectangle(a,b,c,d);
        }
        total %= MOD;
        memo.put(key,total);
        return total;
    }

    static long solve(long n) {
        return rectangle(-n,n,-n,n);
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000L));
    }
}
