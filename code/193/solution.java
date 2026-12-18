class Solver {
    public static void main(String[] args) {
        final long n = (1L << 50) - 1;
        final int cutoff = 1 << 20;
        int[] prefix = new int[cutoff + 1];
        prefix[1] = 1;
        // Sum of mu over the divisors of any integer > 1 is zero.
        for (int d = 1; d <= cutoff / 2; ++d) {
            if (prefix[d] == 0) continue;
            for (int k = 2 * d; k <= cutoff; k += d) prefix[k] -= prefix[d];
        }

        long total = 0;
        for (int d = 1; d <= cutoff; ++d) {
            total += prefix[d] * (n / ((long) d * d));
            prefix[d] += prefix[d - 1];
        }

        // large[i] = M(floor(sqrt(n/i))), where M is the prefix sum of mu.
        int last = (int) (n / (cutoff + 1) / (cutoff + 1));
        long[] large = new long[last + 1];
        for (int i = last; i >= 1; --i) {
            int x = (int) Math.sqrt(n / i);
            long value = 1;
            for (int j = 2; j <= x;) {
                int q = x / j, end = x / q;
                long subtotal = q <= cutoff ? prefix[q] : large[i * j * j];
                value -= (end - j + 1) * subtotal;
                j = end + 1;
            }
            large[i] = value;
            total += value - prefix[cutoff];
        }
        System.out.println(total);
    }
}
