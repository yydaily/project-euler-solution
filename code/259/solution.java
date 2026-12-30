import java.util.HashSet;
import java.util.Set;

class Solver {
    record Fraction(long p, long q) {}

    static long gcd(long a, long b) {
        return b == 0 ? Math.abs(a) : gcd(b, a % b);
    }

    static void add(Set<Fraction> values, long p, long q, boolean last) {
        // Only the complete expression must be a positive integer.
        if (last) {
            if (p % q == 0 && p / q > 0) values.add(new Fraction(p / q, 1));
            return;
        }
        long g = gcd(p, q);
        if (q < 0) g = -g;
        values.add(new Fraction(p / g, q / g));
    }

    static void add(Set<Fraction> values, long p, long q, int len, int left) {
        // For non-integers only multiplication or a reciprocal can work.
        if (len == 8) {
            long digit = left == 0 ? 9 : 1;
            if (digit * p % q != 0 && (left == 0 || digit * q % p != 0)) return;
        }
        add(values, p, q, len == 9);
    }

    public static void main(String[] args) {
        String digits = "123456789";
        @SuppressWarnings("unchecked")
        Set<Fraction>[][] dp = (Set<Fraction>[][]) new Set<?>[9][10];
        for (int len = 1; len <= 9; ++len) {
            for (int l = 0; l + len <= 9; ++l) {
                int r = l + len;
                Set<Fraction> values = dp[l][r] = new HashSet<>();
                values.add(new Fraction(Long.parseLong(digits.substring(l, r)), 1));
                for (int k = l + 1; k < r; ++k) {
                    for (Fraction x : dp[l][k]) {
                        for (Fraction y : dp[k][r]) {
                            long a = x.p, b = x.q, c = y.p, d = y.q;
                            add(values, a * d + b * c, b * d, len, l);
                            add(values, a * d - b * c, b * d, len, l);
                            add(values, a * c, b * d, len, l);
                            if (c != 0) add(values, a * d, b * c, len, l);
                        }
                    }
                }
            }
        }
        long total = 0;
        for (Fraction f : dp[0][9]) total += f.p;
        System.out.println(total);
    }
}
