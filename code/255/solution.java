class Solver {
    static long steps(long low, long high, long x) {
        long total = high - low + 1;
        long y = (x + (low + x - 1) / x) / 2;
        long end = (2 * y + 1 - x) * x;
        while (low <= high) {
            long last = Math.min(high, end);
            if (y != x) {
                // Near convergence only y and y-1 can be fixed points.
                long cut = y * (y - 1);
                if (low > (y - 1) * (y - 2)) {
                    total += last - low + 1;
                    if (low <= cut) total += Math.min(last, cut) - low + 1;
                } else {
                    total += steps(low, last, y);
                }
            }
            low = last + 1;
            ++y;
            end += 2 * x;
        }
        return total;
    }

    public static void main(String[] args) {
        long first = 10000000000000L;
        long total = steps(first, 10 * first - 1, 7000000);
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", (double) total / (9 * first));
    }
}
