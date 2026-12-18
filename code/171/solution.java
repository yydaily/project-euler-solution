import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        final int mod = 1_000_000_000;
        // Count 19-digit strings, allowing leading zeros.
        int[] ways = {1};
        for (int length = 1; length <= 19; ++length) {
            int[] next = new int[81 * length + 1];
            for (int digit = 0; digit <= 9; ++digit) {
                int square = digit * digit;
                for (int s = 0; s < ways.length; ++s) {
                    next[s + square] = (next[s + square] + ways[s]) % mod;
                }
            }
            ways = next;
        }

        // Every position has the same digit sum as the units position.
        long units = 0;
        for (int root = 1; root * root <= 20 * 81; ++root) {
            for (int digit = 1; digit <= 9; ++digit) {
                int rest = root * root - digit * digit;
                if (rest >= 0 && rest < ways.length) units += (long) digit * ways[rest];
            }
        }
        System.out.printf(Locale.ROOT, "%09d%n", units % mod * 111111111 % mod);
    }
}
