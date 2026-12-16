class Solver {
    private static long pentagonal(long n) {
        return n * (3 * n - 1) / 2;
    }

    private static boolean isPentagonal(long value) {
        long discriminant = 24 * value + 1;
        long root = (long) Math.sqrt(discriminant);
        return root * root == discriminant && root % 6 == 5;
    }

    public static void main(String[] args) {
        // Search differences in increasing order, so the first match is minimal.
        for (long n = 1; ; n++) {
            long difference = pentagonal(n);
            // For gap = k - j, P(n) = P(k) - P(j) = P(gap) + 3 * gap * j.
            // Thus gap < n and gap = n (mod 3), since P(i) = i (mod 3).
            for (long gap = n - 3; gap > 0; gap -= 3) {
                long remaining = difference - pentagonal(gap);
                if (remaining % (3 * gap) != 0) {
                    continue;
                }

                long j = remaining / (3 * gap);
                if (isPentagonal(2 * pentagonal(j) + difference)) {
                    System.out.println(difference);
                    return;
                }
            }
        }
    }
}
