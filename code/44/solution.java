import java.util.Arrays;

class Solver {
    private static long pentagonal(long n) {
        return n * (3 * n - 1) / 2;
    }

    private static boolean isPentagonal(long value) {
        long discriminant = 24 * value + 1;
        long root = (long) Math.sqrt(discriminant);
        return root * root == discriminant && root % 6 == 5;
    }

    private static long[] divisors(long value) {
        long[] result = new long[2 * (int) Math.sqrt(value)];
        int count = 0;
        for (long d = 1; d * d <= value; d++) {
            if (value % d != 0) {
                continue;
            }
            result[count++] = d;
            if (d * d != value) {
                result[count++] = value / d;
            }
        }
        return Arrays.copyOf(result, count);
    }

    public static void main(String[] args) {
        // The first successful difference is minimal.
        for (long n = 1; ; n++) {
            long difference = pentagonal(n);
            // 2P(n) = n(3n-1) = gap * (6j + 3gap - 1).
            // The two factors n and 3n-1 are coprime.
            long[] right = divisors(3 * n - 1);
            for (long a : divisors(n)) {
                for (long b : right) {
                    long gap = a * b;
                    if (gap >= n) {
                        continue;
                    }
                    long sixJ = 2 * difference / gap - 3 * gap + 1;
                    if (sixJ % 6 != 0) {
                        continue;
                    }
                    if (isPentagonal(2 * pentagonal(sixJ / 6) + difference)) {
                        System.out.println(difference);
                        return;
                    }
                }
            }
        }
    }
}
