class Solver {
    static long gcd(long a, long b) {
        return b == 0 ? a : gcd(b, a % b);
    }

    static long inverse(long a, long mod) {
        long b = mod, x = 1, y = 0;
        while (b != 0) {
            long k = a / b, r = a % b, next = x - k * y;
            a = b;
            b = r;
            x = y;
            y = next;
        }
        return (x % mod + mod) % mod;
    }

    static long solve(long limit) {
        long count = 0, budget = limit + 1;
        // AM-GM on b/2, b/2, c gives b+c >= 3*t.
        for (long d = 1; 5 * d * d <= 8 * (budget / 6) - 3; d += 2) {
            long square = d * d;
            if (d < 101) {
                // For fixed d/e = b/t, count h = t/e in one residue class.
                for (long e = 1; 5 * e * e <= limit; ++e) {
                    if (gcd(d, e) != 1) continue;
                    long high = (budget * square + 3 * e * e)
                              / ((3 * e + d) * square + 8 * e * e * e);
                    long first = 3 * inverse(8 * e, square) % square;
                    if (first == 0) first = square;
                    count += (high + square - first) / square;
                }
            } else {
                // Large d leaves few possible q = (8*t - 3)/d^2.
                for (long q = 5; q * square <= 8 * (budget / 6) - 3; q += 8) {
                    long t = (q * square + 3) / 8;
                    for (long e = t * d / (budget - 3 * t) + 1; q * e * e + 3 * t <= budget; ++e) {
                        if (t % e == 0 && gcd(e, d) == 1 &&
                            3 * t + t / e * d + q * e * e <= budget) ++count;
                    }
                }
            }
        }
        return count;
    }

    public static void main(String[] args) {
        System.out.println(solve(110000000));
    }
}
