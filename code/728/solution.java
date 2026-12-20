class Solver {
    static long solve(int n) {
        final long mod = 1000000007;
        int[] phi = new int[n + 1];
        for (int i = 1; i <= n; ++i) phi[i] = i;
        for (int p = 2; p <= n; ++p) {
            if (phi[p] != p) continue;
            for (int j = p; j <= n; j += p) phi[j] -= phi[j] / p;
        }

        long total = 2 * n, base = 1;  // k = n
        for (int m = 2; m <= n; ++m) {
            base = 2 * base % mod;
            long weight = m % 2 == 0 ? 2 * phi[m] : 3 * phi[m] / 2;
            long power = base, subtotal = power;
            for (int g = 2; g <= n / m; ++g) {
                power = power * base % mod;
                subtotal += power;
            }
            total = (total + weight * (subtotal % mod)) % mod;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
