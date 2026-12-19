class Solver {
    public static void main(String[] args) {
        int n = 7500000, mod = 1000000009;
        int[] fact = new int[n + 1];
        int[] inv = new int[n + 1];
        int[] left = new int[n + 1];
        int[] right = new int[n + 1];
        fact[0] = left[0] = inv[1] = 1;
        for (int i = 1; i <= n; i++) {
            if (i > 1) inv[i] = mod - (int) ((long) (mod / i) * inv[mod % i] % mod);
            fact[i] = (int) ((long) fact[i - 1] * i % mod);
            left[i] = (int) ((long) left[i - 1] * n % mod * inv[i] % mod);
            right[i] = i == 1 ? 1 :
                (int) ((long) right[i - 1] * (mod + 1 - n) % mod * inv[i] % mod);
        }

        long total = 0;
        for (int k = 1; k <= n; k++) {
            // m is the number of positions left after j blocks of length k.
            for (int j = 1, m = n - k; m >= 0; j++, m -= k) {
                long weight = ((long) (n - 1) * m + (long) n * j) % mod;
                long term = (long) fact[m + j - 1] * left[m] % mod;
                total += term * right[j] % mod * weight % mod;
            }
        }
        System.out.println(total % mod);
    }
}
