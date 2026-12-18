class Solver {
    static final long LIMIT = 25_000_000;

    static long count(long w, long x, long y) {
        // Sides are w+x, w+y, w+x+y, with 0 <= x <= y.
        long total = 0;
        while (true) {
            long p = 3 * w + 2 * (x + y);
            if (p > LIMIT) return total;
            total++;
            if (p + 4 * w + 10 * x > LIMIT) return total;
            if (p + 4 * w + 10 * y > LIMIT) {
                // Only the first branch can fit. Solve 4*x*k^2 + b*k <= remaining.
                long remaining = LIMIT - p, b = 4 * w + 6 * x;
                if (x == 0) return total + remaining / b;
                long d = b * b + 16 * x * remaining;
                long s = (long) Math.sqrt(d);
                while (s * s > d) s--;
                while ((s + 1) * (s + 1) <= d) s++;
                return total + (s - b) / (8 * x);
            }
            if (x != y) total += count(w + 2 * y, y, x + 2 * (w + y));
            if (6 * p - w <= LIMIT) total += count(p, p - w - y, p - w - x);
            // Avoid recursion along the potentially long first branch.
            y += 2 * (w + x);
            w += 2 * x;
        }
    }

    public static void main(String[] args) {
        System.out.println(count(1, 0, 0) + count(1, 0, 1));
    }
}
