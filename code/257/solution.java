class Solver {
    static long gcd(long a, long b) {
        return b == 0 ? a : gcd(b, a % b);
    }

    static long solve(long limit) {
        long count = limit / 3;  // Equilateral triangles.
        for (long k = 1; k <= 2; ++k) {
            long bound = k * (k + 1) * limit;
            for (long n = 1; 2 * (k + 2) * n * n <= bound; ++n) {
                // Mark differences m - n sharing a prime factor with n.
                boolean[] blocked = new boolean[(int) n];
                long remaining = n;
                for (long p = 2; remaining > 1; ++p) {
                    if (p * p > remaining) p = remaining;
                    if (remaining % p != 0) continue;
                    for (long d = p; d < n; d += p) blocked[(int) d] = true;
                    while (remaining % p == 0) remaining /= p;
                }
                // The reduction factor is constant within each residue class modulo 6.
                for (long first = n + 1; first <= n + 6; ++first) {
                    if (gcd(first, gcd(n, 6)) != 1) continue;
                    long common = gcd(first, k + 1);
                    if (k == 2 && (first + n) % 2 == 0) common *= 2;
                    long cap = common * limit;
                    for (long m = first; m * m <= (k + 1) * n * n; m += 6) {
                        long p = (m + n) * (m + (k + 1) * n);
                        if (p > cap) break;
                        if (!blocked[(int) (m - n)]) count += cap / p;
                    }
                }
            }
        }
        return count;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
