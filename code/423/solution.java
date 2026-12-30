class Solver {
    public static void main(String[] args) {
        int limit = 50000000, mod = 1000000007;
        boolean[] composite = new boolean[(limit + 1) / 2];
        for (int p = 3; p * p <= limit; p += 2)
            if (!composite[p / 2])
                for (int j = p * p; j <= limit; j += 2 * p) composite[j / 2] = true;

        // Keep all three counts multiplied by scale = k! r!.
        int k = 0, r = 0;
        long count = 6, boundary = 6, total = 6, scale = 1;
        for (int i = 1; i < limit; i++) {
            int factor;
            if (i == 1 || (i % 2 == 0 && !composite[i / 2])) {
                factor = ++k;
                count = (6 * count * k + boundary * r) % mod;
                boundary = boundary * i % mod;
            } else {
                factor = ++r;
                count = (6 * count - boundary + mod) * r % mod;
                boundary = boundary * (5 * i) % mod;
            }
            total = (total * factor + count) % mod;
            scale = scale * factor % mod;
        }
        for (int e = mod - 2; e > 0; e >>= 1) {
            if ((e & 1) != 0) total = total * scale % mod;
            scale = scale * scale % mod;
        }
        System.out.println(total);
    }
}
