class Solver {
    static final long MOD = 100000007;

    static long inverse(long x) {
        long v = 1;
        for (long e = MOD-2; e > 0; e >>= 1) {
            if ((e&1) != 0) v = v*x%MOD;
            x = x*x%MOD;
        }
        return v;
    }

    static long solve() {
        long[] fib = new long[91];
        java.util.TreeMap<Integer, Long> fact = new java.util.TreeMap<>();
        fib[1] = 1;
        for (int i = 2; i <= 90; ++i) {
            fib[i] = fib[i-1]+fib[i-2];
            for (long x = fib[i]; x > 0; x /= MOD) {
                int d = (int)(x%MOD);
                if (2*d >= MOD) break;
                fact.put(d, 0L);
                int index = 4*d < MOD ? 2*d : (int)(MOD-1-2*d);
                fact.put(index, 0L);
            }
        }
        // Compute only the requested factorials in one increasing scan.
        int pos = 0;
        long value = 1;
        for (int key : fact.keySet()) {
            while (pos < key) value = value*(++pos)%MOD;
            fact.put(key, value);
        }
        long total = 0;
        for (int i = 2; i <= 90; ++i) {
            long central = 1;
            for (long x = fib[i]; x > 0; x /= MOD) {
                int d = (int)(x%MOD);
                if (2*d >= MOD) {
                    central = 0;
                    break;
                }
                long den = fact.get(d)*fact.get(d)%MOD;
                if (4*d < MOD) {
                    central = central*fact.get(2*d)%MOD*inverse(den)%MOD;
                } else {
                    // Wilson: (2d)! * (MOD-1-2d)! = -1 modulo MOD.
                    den = den*fact.get((int)(MOD-1-2*d))%MOD;
                    central = central*(MOD-inverse(den))%MOD;
                }
            }
            long n = fib[i]%MOD;
            total = (total+8*central-3*n*n-2*n-7)%MOD;
        }
        return (total+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
