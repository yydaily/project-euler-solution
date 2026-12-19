class Solver {
    static final long MOD = 1000000007;

    static long count(int k, long n) {
        long[] poly = {1};
        for (int degree = 0; n > 0; degree++, n /= k) {
            int digit = (int)(n%k);
            // Multiply by a power of the length-k geometric sum.
            for (int pass = 0; pass < degree+2; pass++) {
                int len = poly.length;
                long[] out = new long[len+k-1];
                long window = 0;
                for (int i = 0; i < len+k-1; i++) {
                    if (i < len) window += poly[i];
                    if (i >= k) window -= poly[i-k];
                    out[i] = window%MOD;
                }
                poly = out;
            }
            int len = (poly.length+k-1-digit)/k;
            long[] next = new long[len];
            for (int i = 0; i < len; i++) next[i] = poly[i*k+digit];
            poly = next;
        }
        return poly[0];
    }

    static long solve() {
        long total = 0;
        for (int k = 2; k <= 10; k++) total += count(k, 100000000000000L);
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
