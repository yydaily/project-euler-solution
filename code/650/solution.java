class Solver {
    static final int MOD = 1000000007;

    static long power(long a, int e) {
        long result = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) result = result*a%MOD;
            a = a*a%MOD;
        }
        return result;
    }

    static long solve(int limit) {
        boolean[] composite = new boolean[limit+1];
        long[] sums = new long[limit+1];
        java.util.Arrays.fill(sums, 1);
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            for (int j = p*p; j <= limit; j += p) composite[j] = true;
            long inv = power(p, MOD-2), scale = power(p-1, MOD-2);
            long value = p*scale%MOD, decay = 1;
            long jump = power(p, p-1), step = jump*p%MOD;
            for (int m = p; m <= limit; m += p) {
                for (int x = m; x%p == 0; x /= p) {
                    value = value*jump%MOD;
                    decay = decay*inv%MOD;
                }
                // No other multiple of p occurs before m+p.
                int end = Math.min(m+p, limit+1);
                for (int n = m; n < end; ++n) {
                    sums[n] = sums[n]*(value+MOD-scale)%MOD;
                    value = value*decay%MOD;
                }
                jump = jump*step%MOD;
            }
        }
        long total = 0;
        for (int n = 1; n <= limit; ++n) total += sums[n];
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(20000));
    }
}
