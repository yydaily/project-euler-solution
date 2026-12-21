class Solver {
    static final long MOD = 1000000007;

    static long windows(long len) {
        if (len < 5) return 0;
        return ((len-4)%MOD)*((len-3)%MOD)%MOD*500000004%MOD;
    }

    static long chain(long n, long y, int m, int sign) {
        long x = 1, len = 2;
        while (y <= (n-sign*x)/m) {
            long z = m*y + sign*x;
            x = y;
            y = z;
            ++len;
        }
        return windows(len);
    }

    static long solve(long n) {
        int r = 1;
        while (r <= n/r/r/r) ++r;
        int[] phi = new int[r];
        for (int i = 0; i < r; ++i) phi[i] = i;
        long total = windows(n);
        for (int m = 2; m <= r; ++m) {
            if (m < r) {
                if (phi[m] == m)
                    for (int i = m; i < r; i += m) phi[i] -= phi[i]/m;
                for (long q = n/m/m/m/m; q > 0; q /= m)
                    total = (total + q%MOD*phi[m])%MOD;
            }
            total += chain(n, m, m, 1);
            if (m >= 3) total += chain(n, m, m, -1);
        }
        for (int y = 2; y <= 3; ++y) {
            total += chain(n, y, y+1, -1);
            total += chain(n, y, y-1, 1);
        }
        for (long q = n/54; q > 0; q /= 3) ++total;
        // Ends of eight exceptional 5-term and two 6-term sequences.
        int[] ends = {6,9,9,12,16,20,48,60,9,16};
        for (int x : ends) if (x <= n) ++total;
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
