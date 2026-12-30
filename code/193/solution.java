import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        final long n = (1L << 50) - 1;
        final int cutoff = 1 << 20;
        // Unvisited entries are 2. Replace mu(d) by M(d) after sieving its multiples.
        int[] prefix = new int[cutoff + 1];
        Arrays.fill(prefix, 2, cutoff + 1, 2);
        prefix[1] = 1;
        int[] primes = new int[cutoff / 2 + 1];
        int size = 0;
        long total = n;
        for (int d = 2; d <= cutoff; ++d) {
            int mu = prefix[d];
            if (mu == 2) {
                primes[size++] = d;
                mu = -1;
            }
            for (int j = 0; j < size; ++j) {
                int p = primes[j];
                long k = (long) d * p;
                if (k > cutoff) break;
                if (d % p == 0) {
                    prefix[(int) k] = 0;
                    break;
                }
                prefix[(int) k] = -mu;
            }
            if (mu != 0) total += mu * (n / ((long) d * d));
            prefix[d] = prefix[d - 1] + mu;
        }

        // large[i] = M(floor(sqrt(n/i))), where M is the prefix sum of mu.
        int last = (int) (n / (cutoff + 1) / (cutoff + 1));
        long[] large = new long[last + 1];
        for (int i = last; i >= 1; --i) {
            int x = (int) Math.sqrt(n / i);
            int r = (int) Math.sqrt(x);
            // Split d*j <= x at r and remove the overlap of the two strips.
            long value = 1 - x + (long) r * prefix[r];
            for (int j = 2; j <= r; ++j) {
                int q = x / j;
                long subtotal = q <= cutoff ? prefix[q] : large[i * j * j];
                value -= subtotal + q * (prefix[j] - prefix[j - 1]);
            }
            large[i] = value;
            total += value - prefix[cutoff];
        }
        System.out.println(total);
    }
}
