class Solver {
    static long triangle(long x) {
        x %= 999999017;
        return x * (x + 1) / 2 % 999999017;
    }

    public static void main(String[] args) {
        long n = 99999999019L, mod = 999999017;
        int limit = 2000000;
        int[] small = new int[limit + 1];
        for (int i = 1; i <= limit; i++) small[i] = i;
        for (int p = 2; p <= limit; p++)
            if (small[p] == p)
                for (int j = p; j <= limit; j += p) small[j] -= small[j] / p;
        for (int i = 1; i <= limit; i++)
            small[i] = (int) ((small[i - 1] + (long) i * small[i]) % mod);

        int last = (int) (n / (limit + 1));
        int[] large = new int[last + 1];
        long total = n;
        for (int i = last; i >= 1; i--) {
            long x = n / i, y = x % mod;
            // (mod+1)/6 is the inverse of 6 for this modulus.
            long value = y * (y + 1) % mod * (2 * y + 1) % mod * ((mod + 1) / 6) % mod;
            for (long d = 2, end; d <= x; d = end + 1) {
                long q = x / d;
                end = x / q;
                long sub = q <= limit ? small[(int) q] : large[(int) (n / q)];
                value -= (triangle(end) - triangle(d - 1)) * sub % mod;
            }
            large[i] = (int) ((value % mod + mod) % mod);
            total += large[i];
        }
        for (int j = 1; j <= limit; j++)
            total += (n / j - last) % mod * (small[j] - small[j - 1]) % mod;
        System.out.println((total % mod + mod) % mod * ((mod + 1) / 2) % mod);
    }
}
