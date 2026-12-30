class Solver {
    static final long MOD = 1000000007;

    static long power(long a, long e) {
        a %= MOD;
        if (a == 0) return 0;  // Actual exponent is positive.
        long result = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) result = result*a%MOD;
            a = a*a%MOD;
        }
        return result;
    }

    static long solve(long n) {
        int bound = (int)Math.min(n, 5000000L);
        long[] small = new long[bound+1];
        for (int i = 1; i <= bound; i++) small[i] = i;
        for (int p = 2; p <= bound; p++)
            if (small[p] == p)
                for (int j = p; j <= bound; j += p) small[j] -= (int)small[j]/p;
        // Only the hyperbola split needs individual totients, up to sqrt(n).
        long[] phi = java.util.Arrays.copyOf(small, (int)Math.sqrt(n)+1);
        for (int i = 1; i <= bound; i++) small[i] += small[i-1];

        // Totient prefix sums at floor(n/i), modulo MOD and MOD-1.
        int limit = (int)(n/(bound+1));
        long[] count = new long[limit+1];
        long[] exponent = new long[limit+1];
        for (int i = limit; i >= 1; i--) {
            long x = n/i;
            int s = (int)Math.sqrt(x), cut = (int)(x/(bound+1));
            long common = 0, a = 0, b = 0;
            for (int d = 1; d <= s; d++) {
                long q = x/d;
                common += phi[d]*(q-s);
                if (d == 1) continue;
                if (d <= cut) {
                    a += count[i*d];
                    b += exponent[i*d];
                } else common += small[(int)q];
            }
            long u = x, v = x+1;
            if (x%2 == 0) u /= 2;
            else v /= 2;
            long m = MOD-1;
            count[i] = ((u%MOD)*(v%MOD)-common-a)%MOD;
            exponent[i] = ((u%m)*(v%m)-common-b)%m;
        }

        long product = 1, singles = 0, opposite = 0, prev = 0, prevExp = 0;
        for (long left = 1; left <= n; ) {
            long r = n/left, right = n/r;
            long now = right <= bound ? small[(int)right] : count[(int)r];
            long exp = right <= bound ? now : exponent[(int)r];
            long pairs = (4*(now-prev)%MOD+MOD)%MOD;
            long e = (4*(exp-prevExp)%(MOD-1)+MOD-1)%(MOD-1);
            product = product*power(r+1, e)%MOD;
            long term = pairs*(r%MOD)%MOD;
            singles = (singles+term)%MOD;
            opposite = (opposite+term*(r%MOD))%MOD;
            prev = now;
            prevExp = exp;
            left = right+1;
        }
        return ((product*product-1-2*singles*product+opposite)%MOD+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(96889010407L));
    }
}
