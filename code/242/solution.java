class Solver {
    // Sum 2^popcount(i) for 0 <= i < size.
    static long prefix(long size) {
        if (size == 0) return 0;
        long half = size / 2;
        long total = 3 * prefix(half);
        if (size % 2 != 0) total += 1L << Long.bitCount(half);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(prefix((1_000_000_000_000L + 3) / 4));
    }
}
