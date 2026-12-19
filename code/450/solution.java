import java.util.HashSet;
import java.util.Set;

class Solver {
    record Point(long x, long y, long d) {}

    static long triangle(long n) {
        return n * (n + 1) / 2;
    }

    static long axes(long limit) {
        long total = 0;
        for (long r = 3; r <= limit; r++) {
            long half = (r - 1) / 2, step = r & -r;
            long s = step * triangle(half / step);
            total += 4 * r * half - 2 * s;
            if (step > 1) total -= 4 * (step / 2 * triangle(half / (step / 2)) - s);
        }
        return total;
    }

    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return Math.abs(a);
    }

    static long power(long x, int e) {
        long result = 1;
        for (int i = 0; i < e; i++) result *= x;
        return result;
    }

    static long[] complexPower(long x, long y, int e) {
        long a = 1, b = 0;
        for (int i = 0; i < e; i++) {
            long next = a * x - b * y;
            b = a * y + b * x;
            a = next;
        }
        return new long[]{a, b};
    }

    static long extra(int a, int b, long limit) {
        Set<Point> seen = new HashSet<>();
        for (long u = 2; 2 * power(u * u + 1, a) <= limit; u++) {
            for (long v = 1; v < u; v++) {
                long c = u * u + v * v, den = power(c, a);
                if (2 * den > limit) break;
                if (c % 2 == 0 || gcd(u, v) != 1) continue;
                long x = u * u - v * v, y = 2 * u * v;
                long scale = a * power(c, a - b);
                // Four rotations and their conjugates cover all signs and orientations.
                for (int j = 0; j < 4; j++) {
                    long[] h = complexPower(x, y, b);
                    long[] k = complexPower(x, -y, a);
                    long real = scale * h[0] + b * k[0];
                    long imag = scale * h[1] + b * k[1];
                    long g = gcd(gcd(real, imag), den);
                    seen.add(new Point(real / g, imag / g, den / g));
                    seen.add(new Point(real / g, -imag / g, den / g));
                    long next = -y;
                    y = x;
                    x = next;
                }
            }
        }
        long total = 0;
        for (Point p : seen) {
            long count = limit / ((a + b) * p.d);
            total += (Math.abs(p.x) + Math.abs(p.y)) * triangle(count);
        }
        return total;
    }

    public static void main(String[] args) {
        long limit = 1000000, total = axes(limit);
        for (int a = 2; 2 * power(5, a) <= limit; a++)
            for (int b = 1; b < a; b++)
                if (gcd(a, b) == 1) total += extra(a, b, limit);
        System.out.println(total);
    }
}
