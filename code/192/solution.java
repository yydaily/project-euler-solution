import java.math.BigInteger;

class Solver {
    static long denominator(int n, int root) {
        final long limit = 1_000_000_000_000L;
        // The current continued fraction tail is (sqrt(n) + m) / d.
        int m = 0, d = 1, a = root;
        long previous = 1, q = 0;
        while (a * q + previous <= limit) {
            long next = a * q + previous;
            previous = q;
            q = next;
            m = d * a - m;
            d = (n - m * m) / d;
            a = (root + m) / d;
        }

        // Compare the convergent with the last admissible intermediate fraction.
        long t = (limit - previous) / q;
        // The tail is strictly between a and a + 1, and previous / q <= 1.
        if (2 * t < a) return q;
        if (2 * t > a) return t * q + previous;
        long bound = (2 * t * d - m) * q + d * previous;
        if (bound > 0) {
            BigInteger left = BigInteger.valueOf(bound).pow(2);
            BigInteger right = BigInteger.valueOf(n * q).multiply(BigInteger.valueOf(q));
            if (left.compareTo(right) > 0) return t * q + previous;
        }
        return q;
    }

    public static void main(String[] args) {
        long sum = 0;
        for (int n = 2; n <= 100_000; ++n) {
            int root = (int) Math.sqrt(n);
            if (root * root != n) sum += denominator(n, root);
        }
        System.out.println(sum);
    }
}
