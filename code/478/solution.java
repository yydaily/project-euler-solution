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

        long half = 0, bad = 0;
        for (int q = 1; q <= n; q++) {
            // Every primitive direction of span q has the same multiplicity.
            long size = 0;
            int limit = n/q;
            for (int d = 1; d <= limit; d++) {
                if (mu[d] == 0) continue;
                long t = limit/d;
                size += mu[d]*((n/d+1)*t-q*t*(t+1)/2);
            }
            half = (half+3*phi[q]*(size%PERIOD))%PERIOD;
            bad = (bad+6*phi[q]*(1-power(PERIOD-size%PERIOD)))%MOD;
        }
        long choices = power(half);
        return ((2*choices*choices-1-bad*choices)%MOD+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
