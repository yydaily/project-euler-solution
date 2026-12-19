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
            long value = p, decay = 1;
            for (int n = p; n <= limit; ++n) {
                value = value*decay%MOD;
                if (n%p == 0) {
                    long jump = power(p, n-1);
                    for (int x = n; x%p == 0; x /= p) {
                        value = value*jump%MOD;
                        decay = decay*inv%MOD;
                    }
                }
                sums[n] = sums[n]*(value-1)%MOD*scale%MOD;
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
