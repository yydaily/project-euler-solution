class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long duplicate(long side, long k, long sum, long low, long high) {
        if (side >= 0 || k * k % side != 0) return 0;
        long twice = sum + k * k / side;
        return twice % 2 == 0 && 2 * low <= twice && twice <= 2 * high ? 1 : 0;
    }

    static long contribution(long k, long u, long v, long x) {
        // Count the endpoint angles together by reflection.
        long p = k - u, q = v - k;
        long lo = Math.max(-x, q - x);
        long hi = (p > 0 ? (p + 1) / 2 : p / 2) - 1;
        long total = 2 * Math.max(0L, hi - lo + 1);
        long low = Math.max(1 - (k + u + 1) / 2, k + v - x);
        long high = Math.min((k + v - 1) / 2, x - k - u);
        total += Math.max(0L, high - low + 1);
        return total - duplicate(p, k, p + q, lo, hi)
                     - 2 * duplicate(q, k, p + q, lo, hi);
    }

    static long solve(long limit, long x) {
        long total = 0, cap = 2 * x + limit;
        for (long a = 1; a <= limit && a * a <= cap; a += 2) {
            for (long b = 1; a * b <= limit && 2 * b * b <= cap; ++b) {
                if (gcd(a, b) != 1) continue;
                long u = a * a, v = 2 * b * b, k = a * b;
                long end = Math.min(limit / k, cap / Math.max(u, v));
                for (long t = 1; t <= end; ++t) {
                    total += contribution(t * k, t * u, t * v, x);
                    total += contribution(t * k, t * v, t * u, x);
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000, 1000000000));
    }
}
