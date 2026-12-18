import java.util.BitSet;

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

        // Mark prefix sums modulo the digit sum of one period.
        BitSet endpoint = new BitSet(size);
        int sum = 0;
        for (int i = 0; i < digits.length(); ++i) {
            endpoint.set(sum % size);
            sum += digits.charAt(i) - '0';
        }

        long full = limit / size, tail = limit % size;
        long total = 0;
        for (int k = 1; k <= size; ++k) {
            int target = k % size;
            for (int i = 0; i < digits.length(); ++i) {
                if (endpoint.get(target)) {
                    total += (full + (k <= tail ? 1 : 0)) * (i + 1);
                    break;
                }
                target += digits.charAt(i) - '0';
                if (target >= size) target -= size;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2_000_000_000_000_000L));
    }
}
