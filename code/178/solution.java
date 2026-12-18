class Solver {
    // Count step numbers confined to [low, high], with no leading zero.
    static long count(int low, int high) {
        long[] ways = new long[10];
        for (int d = Math.max(1, low); d <= high; ++d) ways[d] = 1;
        long total = 0;
        for (int length = 1; length <= 40; ++length) {
            for (long value : ways) total += value;
            long[] next = new long[10];
            for (int d = low; d < high; ++d) {
                next[d] += ways[d + 1];
                next[d + 1] += ways[d];
            }
            ways = next;
        }
        return total;
    }

    public static void main(String[] args) {
        // Visiting 0 and 9 forces a visit to every digit in between.
        System.out.println(count(0, 9) - count(1, 9) - count(0, 8) + count(1, 8));
    }
}
