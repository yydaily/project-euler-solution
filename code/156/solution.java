class Solver {
    // hits counts the target digit in the common prefix of this block.
    static long search(int digit, long start, long size, int places, int hits, long before) {
        if (size == 1) return before + hits == start ? start : 0;

        long width = size / 10;
        long suffixHits = (places - 1) * (width / 10);
        long total = 0;
        for (int next = 0; next < 10; ++next) {
            int count = hits + (next == digit ? 1 : 0);
            long after = before + count * width + suffixHits;
            // The cumulative count is nondecreasing throughout the block.
            if (before < start + width && after >= start) {
                total += search(digit, start, width, places - 1, count, before);
            }
            start += width;
            before = after;
        }
        return total;
    }

    public static void main(String[] args) {
        long total = 0;
        for (int d = 1; d <= 9; ++d) {
            total += search(d, 0, 100_000_000_000L, 11, 0, 0);
        }
        System.out.println(total);
    }
}
