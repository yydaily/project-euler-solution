class Solver {
    public static void main(String[] args) {
        // Index by the number of required symbols still missing after the first digit.
        long[] counts = {0, 0, 2, 13};
        long total = 0;
        for (int length = 2; length <= 16; ++length) {
            long[] next = new long[4];
            for (int m = 0; m <= 3; ++m) {
                next[m] += (16 - m) * counts[m];
                if (m > 0) next[m - 1] += m * counts[m];
            }
            counts = next;
            total += counts[0];
        }
        System.out.printf("%X%n", total);
    }
}
