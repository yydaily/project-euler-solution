class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long fourth(long x) {
        return x*x*x*x;
    }

    static long solve(long n) {
        long mod = 1000000000, total = 0;
        int limit = 0;
        while (fourth(limit+1) <= 2*n) ++limit;
        long[] mu = new long[limit+2], odd = new long[limit+1], allB = new long[limit+1];
        mu[1] = 1;
        for (int d = 1; d <= limit; d += 2) {
            if (mu[d] == 0) continue;
            for (int j = 3*d; j <= limit; j += 2*d) mu[j] -= mu[d];

            // Prefix sums on all multiples and on odd multiples of d.
            int hi = limit / d, last = (hi+1)/2;
            for (int i = 1; i <= hi; ++i) {
                long v = fourth(i*d);
                allB[i] = allB[i-1] + v % mod;
                if (i%2 != 0) odd[(i+1)/2] = odd[i/2] + (v-1)/8 % mod;
            }
            int split = 0;
            for (long a = d; a <= limit; a += 2*d) {
                long u = fourth(a);
                int lo = (int)((a/d+1)/2);
                while (last > lo && u + fourth((2*last-1)*d) > 2*n) --last;
                if (last > lo) {
                    long part = (last-lo)*(3*((u-1)/8 % mod) + 1 + a*d*(last+lo));
                    part += 5*(odd[last]-odd[lo]);
                    total += mu[d]*part;
                }
                while (hi > 0 && 4*(u + 4*fourth(hi*d)) > n) --hi;
                if (hi > 0) {
                    while (split < hi && 4*fourth((split+1)*d) < u) ++split;
                    int k = split < hi ? split : hi;
                    long part = (3*hi+2*k)*(u % mod) + 20*allB[hi] - 8*allB[k];
                    part += 2*a*d*hi*(hi+1);
                    total += mu[d]*part;
                }
                total %= mod;
                if (hi == 0 && last <= lo) break;
            }
        }
        return (total+mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
