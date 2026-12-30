class Solver {
    static long solve(long n) {
        final int bound = (int) Math.sqrt(n);
        final long mod = 1000000007;
        int cut = Math.min(bound, (int)Math.pow(n, 0.4) + 1);
        long[] jordan = new long[cut + 1];
        for (int d = 1; d <= cut; ++d) jordan[d] = (long) d * d;
        for (int p = 2; p <= cut; ++p) {
            long square = (long) p * p;
            if (jordan[p] != square) continue;
            for (int j = p; j <= cut; j += p)
                jordan[j] -= jordan[j] / square;
        }
        long total = 0;
        for (long d = 1; d <= cut; ++d) {
            total += jordan[(int)d] * (n/(d*d)) % mod;
            jordan[(int)d] = (jordan[(int)d-1]+jordan[(int)d])%mod;
        }

        // For d > cut, collect all weights with t*d^2 <= n by prefix sums.
        int size = (int)(n/((long)(cut+1)*(cut+1)));
        long[] large = new long[size+1];
        for (int t = size; t >= 1; --t) {
            long x = (long)Math.sqrt(n/t);
            long value = x*(x+1)%mod*(2*x+1)%mod*166666668%mod;
            for (long i = 2; i <= x; ) {
                long q = x/i, last = x/q;
                long sub = q <= cut ? jordan[(int)q] : large[(int)(t*i*i)];
                value -= (last-i+1)*sub;
                i = last+1;
            }
            large[t] = (value%mod+mod)%mod;
            total += large[t]-jordan[cut];
        }
        return (total%mod+mod)%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
