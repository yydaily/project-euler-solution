class Solver {
    static final long mod = 1001961001;

    static long solve(int n) {
        int[] phi = new int[n+1];
        for (int i = 1; i <= n; ++i) phi[i] = i;
        for (int p = 2; p <= n; ++p) {
            if (phi[p] != p) continue;
            for (int i = p; i <= n; i += p) phi[i] -= phi[i] / p;
        }
        long sum = 0, powers = 0, m = 0;
        for (int d = n; d >= 1; --d) {
            if (d % 4 == 2) continue;
            while (m < n / d) {
                ++m;
                long square = m * m % mod;
                long cube = square * m % mod;
                powers = (powers + cube * cube % mod * m) % mod;
            }
            long factor = (long)phi[d] * d % mod * d % mod * d % mod;
            if (d % 4 == 0) factor = factor * 16 % mod;
            sum = (sum + factor * powers) % mod;
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(12345678));
    }
}
