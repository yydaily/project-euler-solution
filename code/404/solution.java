class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long count(long limit) {
        long cap = (long)Math.sqrt(limit);
        long total = 0;
        for (long m = 1; m * m <= cap; ++m) {
            for (long n = 1 + m % 2; m * m + n * n <= cap; n += 2) {
                long u = m * m - n * n, v = 2 * m * n;
                long a = Math.abs(2 * u - v), b = Math.abs(u + 2 * v);
                if (a >= 2 * b || b >= 2 * a || a * b > 2 * limit) continue;
                if (a % 5 == 0 || gcd(m, n) != 1) continue;
                total += limit / (a * b / 2);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(count(100000000000000000L));
    }
}
