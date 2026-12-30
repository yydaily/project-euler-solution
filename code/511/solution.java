class Solver {
    static final long MOD = 1000000000;

    static long[] product(long[] a, long[] b, int start, int k) {
        long[] raw = new long[2*k];
        if (k <= 96) {
            // In each batch, a cell receives at most eight products.
            for (int i = 0; i < k; i++) {
                if (a[start+i] != 0)
                    for (int j = 0; j < k; j++) raw[i+j] += a[start+i]*b[start+j];
                if (i%8 == 7 || i == k-1)
                    for (int j = 0; j < 2*k; j++) raw[j] %= MOD;
            }
            return raw;
        }

        int m = (k+1)/2;
        long[] x = new long[m], y = new long[m];
        for (int i = 0; i < m; i++) {
            x[i] = (a[start+i]+(i+m < k ? a[start+i+m] : 0))%MOD;
            y[i] = (b[start+i]+(i+m < k ? b[start+i+m] : 0))%MOD;
        }
        long[] lo = product(a, b, start, m);
        long[] hi = product(a, b, start+m, k-m);
        long[] mid = product(x, y, 0, m);
        System.arraycopy(lo, 0, raw, 0, lo.length);
        System.arraycopy(hi, 0, raw, 2*m, hi.length);
        for (int i = 0; i < 2*m; i++) {
            long cross = mid[i]-lo[i]-(i < hi.length ? hi[i] : 0);
            raw[i+m] = (raw[i+m]+cross+2*MOD)%MOD;
        }
        return raw;
    }

    static long[] multiply(long[] a, long[] b) {
        int k = a.length;
        long[] raw = product(a, b, 0, k);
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
