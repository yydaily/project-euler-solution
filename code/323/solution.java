class Solver {
    static double expected(int bits) {
        double total = 0, missing = 1;
        // For 32 bits the tail after 64 rounds is at most 32 * 2^-63.
        for (int k = 0; k < 64; ++k) {
            total += 1 - Math.pow(1 - missing, bits);
            missing /= 2;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", expected(32));
    }
}
