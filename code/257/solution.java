class Solver {
    static long gcd(long a, long b) {
        return b == 0 ? a : gcd(b, a % b);
    }

    static long solve(long limit) {
        long count = limit / 3;  // Equilateral triangles.
        for (long k = 1; k <= 2; ++k) {
            long bound = k * (k + 1) * limit;
            for (long n = 1; 2 * (k + 2) * n * n <= bound; ++n) {
                for (long m = n + 1; m * m <= (k + 1) * n * n; ++m) {
                    long p = (m + n) * (m + (k + 1) * n);
                    if (p > bound) break;
                    if (gcd(m, n) != 1) continue;
                    long common = gcd(m, k + 1);
                    if (k == 2 && (m + n) % 2 == 0) common *= 2;
                    count += limit / (p / common);
                }
            }
        }
        return count;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
