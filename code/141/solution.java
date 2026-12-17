import java.util.HashSet;
import java.util.Set;

class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    public static void main(String[] args) {
        final long limit = 1_000_000_000_000L;
        Set<Long> squares = new HashSet<>();
        for (long a = 2; a * a * a + 1 < limit; a++) {
            long cube = a * a * a;
            for (long b = 1; b < a && cube * b + b * b < limit; b++) {
                if (gcd(a, b) != 1)
                    continue;
                // The progression is c*b^2, c*a*b, c*a^2.
                for (long c = 1; ; c++) {
                    long n = c * (cube * b * c + b * b);
                    if (n >= limit)
                        break;
                    long root = (long) Math.sqrt(n);
                    if (root * root == n)
                        squares.add(n);
                }
            }
        }
        long total = 0;
        for (long n : squares)
            total += n;
        System.out.println(total);
    }
}
