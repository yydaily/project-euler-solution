class Solver {
    public static void main(String[] args) {
        final int limit = 1_000_000;
        int n = 100, r = 0, count = 0;
        long value = 1;  // C(n, r)

        // Search the increasing half of each row, starting at the bottom.
        while (2 * r <= n) {
            if (value <= limit) {
                value = value * (n - r) / (r + 1);  // C(n, r + 1)
                r++;
            } else {
                // By symmetry, every column from r through n - r qualifies.
                count += n - 2 * r + 1;
                // Earlier columns cannot grow when n decreases, so keep r.
                value = value * (n - r) / n;  // C(n - 1, r)
                n--;
            }
        }
        System.out.println(count);
    }
}
