class Solver {
    static long mod = 135707531;

    static long pairs(long length, long d) {
        long k = (length - 1) / d;
        return length + k * (2 * length - (k + 1) * d);
    }

    public static void main(String[] args) {
        int limit = 12345;
        long x = limit + 1, y = 6790, v = x * y;
        int[] phi = new int[limit + 1];
        int[] jordan = new int[limit + 1];
        for (int i = 1; i <= limit; i++) {
            phi[i] = i;
            jordan[i] = i * i;
        }
        for (int p = 2; p <= limit; p++) {
            if (phi[p] != p) continue;
            for (int j = p; j <= limit; j += p) {
                phi[j] -= phi[j] / p;
                jordan[j] -= jordan[j] / (p * p);
            }
        }
        long g1 = 0, g2 = 0;
        for (int d = 1; d <= limit; d++) {
            long count = (pairs(x, d) * pairs(y, d) - v) / 2 % mod;
            g1 = (g1 + phi[d] * count) % mod;
            g2 = (g2 + jordan[d] * count) % mod;
        }

        long inv2 = (mod + 1) / 2, inv3 = (mod + 1) / 3;
        long inv6 = inv2 * inv3 % mod;
        long c2 = v * (v - 1) / 2 % mod;
        long c3 = c2 * (v - 2) % mod * inv3 % mod;
        long c4 = c3 * (v - 3) % mod * inv2 % mod * inv2 % mod;
        long lines3 = g1 - c2;
        long lines4 = (g2 - 3 * g1 + 2 * c2) * inv2 % mod;
        long general = (c4 - (v - 3) * lines3 + 3 * lines4) % mod;

        long widths = x * x * (x * x - 1) / 12 % mod;
        long vertical = y * y * (y * y - 1) / 12 % mod * x % mod;
        long inner = ((y * y - 1) * (11 * widths + x * (x - 1) / 2) + 6 * widths) % mod;
        long area = (y * y * inner - 6 * (g2 - vertical)) % mod * inv6 % mod * inv6 % mod;
        long boundary = ((v - 2) * g1 - 2 * (g2 - g1)) % mod;
        long answer = general + area - boundary + 2 * (c3 - lines3);
        System.out.println((answer % mod + mod) % mod);
    }
}
