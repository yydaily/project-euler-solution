class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    public static void main(String[] args) {
        final int limit = 100000000;
        long total = limit / 3;  // Equilateral triangles.
        // 60 degrees: the common divisor is 1 or 3.
        for (int n = 2; n * n <= limit; ++n) {
            for (int m = 1; m < n && n * (n + m) <= limit; ++m) {
                int p = n * (n + m);
                if ((n - m) % 3 != 0) p *= 3;
                if (p <= limit && gcd(m, n) == 1) total += limit / p;
            }
        }
        for (int m = 2; 2 * m * m <= limit; ++m) {
            // 90 degrees: coprime parameters of opposite parity.
            for (int n = 1 + m % 2; n < m; n += 2) {
                int p = 2 * m * (m + n);
                if (p > limit) break;
                if (gcd(m, n) == 1) total += limit / p;
            }
            // 120 degrees: choose the orientation with m-n not divisible by 3.
            for (int n = 1; n < m; ++n) {
                int p = (2 * m + n) * (m + n);
                if (p > limit) break;
                if ((m - n) % 3 != 0 && gcd(m, n) == 1) total += limit / p;
            }
        }
        System.out.println(total);
    }
}
