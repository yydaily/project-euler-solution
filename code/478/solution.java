class Solver {
    static final long MOD = 214358881; // 11^8
    static final long PERIOD = 194871710; // phi(11^8)

    static long power(long exponent) {
        long result = 1, base = 2;
        while (exponent > 0) {
            if ((exponent & 1) != 0) result = result*base%MOD;
            base = base*base%MOD;
            exponent /= 2;
        }
        return result;
    }

    static long solve(int n) {
        int[] phi = new int[n+1];
        byte[] mu = new byte[n+1];
        for (int i = 1; i <= n; i++) {
            phi[i] = i;
            mu[i] = 1;
        }
        for (int p = 2; p <= n; p++) {
            if (phi[p] != p) continue;
            for (int j = p; j <= n; j += p) {
                phi[j] -= phi[j]/p;
                mu[j] *= -1;
            }
            if (p <= n/p)
                for (int j = p*p; j <= n; j += p*p) mu[j] = 0;
        }

        // Group Mobius weights by the distinct quotients n / d.
        int capacity = 2*(int)Math.sqrt(n)+2, blocks = 0;
        int[] quot = new int[capacity], coeff = new int[capacity];
        for (int d = 1; d <= n; ) {
            int m = n/d, end = n/m, w = 0;
            while (d <= end) w += mu[d++];
            if (w != 0) {
                quot[blocks] = m;
                coeff[blocks++] = w;
            }
        }
        long half = 0, bad = 0;
        for (int lo = 1; lo <= n; ) {
            int hi = n/(n/lo);
            // Within this block size decreases by a constant at every step.
            long size = 0, drop = 0;
            for (int i = 0; i < blocks && quot[i] >= lo; i++) {
                long m = quot[i], t = m/lo, tri = t*(t+1)/2;
                size += coeff[i]*((m+1)*t-lo*tri);
                drop += coeff[i]*tri;
            }
            long inv = power(PERIOD-size%PERIOD), ratio = power(drop%PERIOD);
            for (int q = lo; q <= hi; q++) {
                half = (half+3*phi[q]*(size%PERIOD))%PERIOD;
                bad = (bad+6*phi[q]*(1-inv))%MOD;
                size -= drop;
                inv = inv*ratio%MOD;
            }
            lo = hi+1;
        }
        long choices = power(half);
        return ((2*choices*choices-1-bad*choices)%MOD+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
