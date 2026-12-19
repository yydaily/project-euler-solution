class Solver {
    static final long MOD = 1000000000;

    static long[] multiply(long[] a, long[] b) {
        int k = a.length;
        long[] raw = new long[2*k];
        // In each batch, a cell receives at most eight products.
        for (int i = 0; i < k; i++) {
            if (a[i] != 0)
                for (int j = 0; j < k; j++) raw[i+j] += a[i]*b[j];
            if (i%8 == 7 || i == k-1)
                for (int j = 0; j < 2*k; j++) raw[j] %= MOD;
        }
        long[] result = new long[k];
        for (int i = 0; i < k; i++) result[i] = (raw[i]+raw[i+k])%MOD;
        return result;
    }

    static long solve(long n, int k) {
        long[] base = new long[k], result = new long[k];
        for (long d = 1; d*d <= n; d++) {
            if (n%d != 0) continue;
            base[(int)(d%k)]++;
            if (d*d != n) base[(int)(n/d%k)]++;
        }
        result[0] = 1;
        for (long e = n; e > 0; e >>= 1) {
            if ((e&1) != 0) result = multiply(result,base);
            if (e > 1) base = multiply(base,base);
        }
        return result[(int)((k-n%k)%k)];
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(1234567898765L,4321));
    }
}
