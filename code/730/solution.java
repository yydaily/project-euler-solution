class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long descendants(long p, long q, long r, long limit) {
        long count = 0;
        while (true) {
            ++count;
            long gap = q - p;
            if (7 * r - 5 * gap > limit) return count;
            if (7 * r + 5 * gap <= limit) {
                if (gap != 0) {
                    long step = 2 * (r + gap);
                    count += descendants(step - q, step + p, step + r, limit);
                }
                if (7 * r + 5 * (p + q) <= limit) {
                    long step = 2 * (r + p + q);
                    count += descendants(step - q, step - p, step + r, limit);
                }
            }
            // Continue along the cheapest branch without growing the stack.
            long step = 2 * (r - gap);
            p = step - p;
            q += step;
            r += step;
        }
    }

    static long solve(int m, long limit) {
        long total = 0;
        for (int q = 0; q <= Math.max(1, m / 2); ++q) {
            for (int p = 0; p <= q; ++p) {
                for (int r = Math.max(1, p + q); r * r <= p * p + q * q + m; ++r) {
                    if (p + q + r > limit || gcd(gcd(p, q), r) != 1) continue;
                    if (p > 0) ++total;
                    for (int i = 0; i < (p == 0 ? 1 : 2); ++i) {
                        for (int j = 0; j < (q == 0 ? 1 : 2); ++j) {
                            int x = i == 0 ? p : -p, y = j == 0 ? q : -q;
                            if (p == q && x > y) continue;
                            int step = 2 * (r - x - y);
                            if (step > 0 && x + y + r + 3 * step <= limit)
                                total += descendants(step + Math.min(x, y),
                                                     step + Math.max(x, y), step + r, limit);
                        }
                    }
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100, 100000000));
    }
}
