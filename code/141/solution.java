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

    static long squarefreePart(long n) {
        for (long d = 2; d * d <= n; d++)
            while (n % (d * d) == 0)
                n /= d * d;
        return n;
    }

    public static void main(String[] args) {
        final long limit = 1_000_000_000_000L;
        Set<Long> squares = new HashSet<>();
        for (long b = 1; ; b++) {
            long minCube = (b + 1) * (b + 1) * (b + 1);
            if (minCube * b + b * b >= limit)
                break;
            long required = squarefreePart(b);
            for (long s = 1; s <= b; s++) {
                // The squarefree part of c must divide b, and vice versa.
                if (b % s != 0 || squarefreePart(s) != s)
                    continue;
                for (long t = 1; ; t++) {
                    long c = s * t * t;
                    long leading = b * c * c, offset = b * b * c;
                    if (minCube * leading + offset >= limit)
                        break;
                    if (c % required != 0)
                        continue;
                    for (long a = b + 1; ; a++) {
                        long n = a * a * a * leading + offset;
                        if (n >= limit)
                            break;
                        long root = (long) Math.sqrt(n);
                        if (root * root == n && gcd(a, b) == 1)
                            squares.add(n);
                    }
                }
            }
        }
        long total = 0;
        for (long n : squares)
            total += n;
        System.out.println(total);
    }
}
