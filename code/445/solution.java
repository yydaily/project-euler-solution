class Solver {
    static long power(long a, long e, long mod) {
        long r = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) r = r * a % mod;
            a = a * a % mod;
        }
        return r;
    }

    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    public static void main(String[] args) {
        int n = 10000000, mod = 1000000007;
        int bound = (int) Math.sqrt(n);
        short[] factor = new short[n + 1];
        int[] powers = new int[bound + 1];
        int[] inverse = new int[n + 2];
        for (int p = 2; p <= bound; p++)
            if (factor[p] == 0)
                for (int j = p * p; j <= n; j += p) factor[j] = (short) p;
        for (int i = 1; i <= bound; i++) powers[i] = 1;

        long total = 0, product = 1;
        for (int k = 1; k <= n / 2; k++) {
            int common = gcd(n + 1, k);
            for (int side = 0; side < 2; side++) {
                int x = (side == 0 ? n + 1 - k : k) / common;
                while (x > 1) {
                    int p = factor[x] == 0 ? x : factor[x];
                    int old, value;
                    if (p > bound) {
                        // Then x == p and the binomial exponent is either 0 or 1.
                        old = side == 0 ? 1 : p;
                        value = side == 0 ? p : 1;
                        x = 1;
                    } else {
                        old = value = powers[p];
                        do {
                            x /= p;
                            value = side == 0 ? value * p : value / p;
                        } while (x % p == 0);
                        powers[p] = value;
                    }
                    if (old > 1) {
                        if (inverse[old + 1] == 0)
                            inverse[old + 1] = (int) power(old + 1, mod - 2, mod);
                        product = product * inverse[old + 1] % mod;
                    }
                    if (value > 1) product = product * (value + 1) % mod;
                }
            }
            total += 2 * k == n ? product : 2 * product;
        }
        System.out.println((total - power(2, n, mod) + 2 + mod) % mod);
    }
}
