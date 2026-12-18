import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

class Solver {
    static final int ORDER = 35;
    static long scale = 1;
    static final Set<Long> sums = new HashSet<>();

    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    // Store scale * (x + y + z) so equality and addition are exact.
    static void add(long xySum, int num, int den) {
        if (num >= den) return;
        long g = gcd(num, den);
        if (den / g <= ORDER) sums.add(xySum + (num / g) * (scale / (den / g)));
    }

    public static void main(String[] args) {
        List<int[]> fractions = new ArrayList<>();
        for (int b = 2; b <= ORDER; ++b) {
            scale = scale / gcd(scale, b) * b;
            for (int a = 1; a < b; ++a) {
                if (gcd(a, b) == 1) fractions.add(new int[]{a, b});
            }
        }

        for (int i = 0; i < fractions.size(); ++i) {
            int[] x = fractions.get(i);
            for (int j = i; j < fractions.size(); ++j) {
                int[] y = fractions.get(j);
                int a = x[0] * y[1], b = y[0] * x[1], d = x[1] * y[1];
                long xySum = x[0] * (scale / x[1]) + y[0] * (scale / y[1]);
                // Exponents 1, -1, 2, -2 respectively.
                add(xySum, a + b, d);
                add(xySum, a * b, d * (a + b));
                int square = a * a + b * b;
                int root = (int) Math.sqrt(square);
                if (root * root == square) {
                    add(xySum, root, d);
                    add(xySum, a * b, d * root);
                }
            }
        }
        long total = 0;
        for (long value : sums) total += value;
        System.out.println((total + scale) / gcd(total, scale));
    }
}
