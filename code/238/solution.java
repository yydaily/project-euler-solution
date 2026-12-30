class Solver {
    static StringBuilder period() {
        final long seed = 14025256;
        long value = seed;
        StringBuilder digits = new StringBuilder();
        do {
            digits.append(value);
            value = value * value % 20300713;
        } while (value != seed);
        return digits;
    }

    static long solve(long limit) {
        StringBuilder digits = period();
        int size = 0;
        for (int i = 0; i < digits.length(); ++i) size += digits.charAt(i) - '0';

        // Bit k-1 marks a positive prefix sum k. Pad with one zero word.
        long[] ends = new long[(size + 63) / 64 + 1];
        int end = -1;
        for (int i = 0; i < digits.length(); ++i) {
            end += digits.charAt(i) - '0';
            ends[end / 64] |= 1L << (end % 64);
        }

        long full = limit / size, total = 0;
        int tail = (int) (limit % size);
        for (int first = 0; first < size;) {
            // Keep all targets in this block at the same multiplicity.
            int width = Math.min(64, (first < tail ? tail : size) - first);
            long copies = full + (first < tail ? 1 : 0);
            long remaining = -1L >>> (64 - width);
            int target = first;
            for (int i = 0; i < digits.length() && remaining != 0; ++i) {
                // Read 64 consecutive bits, wrapping at the digit sum of the period.
                int j = target / 64, shift = target % 64;
                long window = ends[j] >>> shift;
                if (shift != 0) window |= ends[j + 1] << (64 - shift);
                if (size - target < width) window |= ends[0] << (size - target);
                long reached = remaining & window;
                remaining ^= reached;
                total += copies * (i + 1) * Long.bitCount(reached);
                target += digits.charAt(i) - '0';
                if (target >= size) target -= size;
            }
            first += width;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2_000_000_000_000_000L));
    }
}
