class Solver {
    static long steps(long low, long high, long x) {
        long total = high - low + 1;
        while (low <= high) {
            long y = (x + (low + x - 1) / x) / 2;
            long last = Math.min(high, (2 * y + 1 - x) * x);
            if (y != x) {
                // The entire block may reach a fixed point on its next step.
                if (y * (y - 1) < low && last <= y * (y + 1)) {
                    total += last - low + 1;
                } else {
                    total += steps(low, last, y);
                }
            }
            low = last + 1;
        }
        return total;
    }

    public static void main(String[] args) {
        long first = 10000000000000L;
        long total = steps(first, 10 * first - 1, 7000000);
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", (double) total / (9 * first));
    }
}
