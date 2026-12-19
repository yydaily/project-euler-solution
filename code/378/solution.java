import java.util.Arrays;

class Solver {
    static long solve(int n) {
        // odd[j] counts the divisors of 2*j+1, in complementary pairs.
        short[] odd = new short[(n+2)/2];
        Arrays.fill(odd, (short) 2);
        odd[0] = 1;
        for (int d = 3; d*d <= n+1; d += 2) {
            for (int j = d*d/2; j < odd.length; j += d) odd[j] += 2;
            --odd[d*d/2];
        }

        // Suffix Fenwick trees for singles and decreasing pairs.
        final int size = 1 << 16;
        final long mod = 1000000000000000000L;
        long[] singles = new long[size], pairs = new long[size];
        long total = 0;
        for (int i = 1; i <= n; ++i) {
            int k = (i+1)/2, e = Integer.numberOfTrailingZeros(k);
            int count = (e+1) * odd[k >> (e+1)] * odd[i/2];
            long larger = 0, triples = 0;
            for (int j = count+1; j < size; j += j & -j) {
                larger += singles[j];
                triples += pairs[j];
            }
            for (int j = count; j > 0; j -= j & -j) {
                ++singles[j];
                pairs[j] += larger;
            }
            total += triples;
            if (total >= mod) total -= mod;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf("%018d%n", solve(60000000));
    }
}
