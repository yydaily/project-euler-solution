class Solver {
    static long solve(int n) {
        if (n % 2 != 0) return 0;
        final long mod = 1000000007;
        int m = n/2;
        if (m == 0) return 1;
        long[] f = new long[m+1];
        f[1] = 1;
        long previous = 0;
        for (int k = 1; k < m; ++k) {
            long half = 0;
            for (int j = 1; j < (k+1)/2; ++j) {
                half += f[j]*f[k-j];
                if (j % 8 == 0) half %= mod;
            }
            long square = 2*(half % mod);
            if (k % 2 == 0) square += f[k/2]*f[k/2];
            f[k+1] = ((2*k+3)*f[k] + square + mod - previous) % mod;
            previous = (f[k] + square) % mod;
        }
        return f[m];
    }

    public static void main(String[] args) {
        System.out.println(solve(50000));
    }
}
