import java.util.BitSet;

class Solver {
    public static void main(String[] args) {
        final int limit = 40_000_000, half = limit / 2;
        // Only the lower half can be used when computing another prime's weight.
        short[] weight = new short[half / 2];
        BitSet composite = new BitSet(half / 2);
        for (int p = 3; p * p < limit; p += 2) {
            if (weight[p / 2] != 0) continue;
            int n = p * p;
            for (; n < half; n += 2 * p) weight[n / 2] = (short) p;
            for (; n < limit; n += 2 * p) composite.set((n - half) / 2);
        }

        long total = 0;
        for (int n = 3; n < limit; n += 2) {
            if (n < half) {
                int p = weight[n / 2];
                if (p != 0) {
                    weight[n / 2] = (short) (weight[p / 2] + weight[n / p / 2]);
                    continue;
                }
            } else if (composite.get((n - half) / 2)) {
                continue;
            }

            int a = Integer.numberOfTrailingZeros(n - 1);
            int odd = (n - 1) >> a;
            int value = a + weight[odd / 2];
            if (n < half) weight[n / 2] = (short) value;
            if (value + 2 == 25) total += n;
        }
        System.out.println(total);
    }
}
