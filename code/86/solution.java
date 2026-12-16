class Solver {
    private static int gcd(int a, int b) {
        while (b != 0) {
            int remainder = a % b;
            a = b;
            b = remainder;
        }
        return a;
    }

    private static void add(int[] counts, int longest, int pairSum) {
        if (pairSum > 2 * longest)
            return;
        for (int c = longest, s = pairSum; c < counts.length; c += longest, s += pairSum)
            // a + b = s and 1 <= a <= b <= c.
            counts[c] += s / 2 - Math.max(1, s - c) + 1;
    }

    public static void main(String[] args) {
        for (int limit = 1; ; limit *= 2) {
            int[] counts = new int[limit + 1];
            // The hypotenuse is at most sqrt(5) * limit, hence m^2 < 3 * limit.
            for (int m = 2; m * m <= 3 * limit; m++) {
                for (int n = 1 + m % 2; n < m; n += 2) {
                    if (gcd(m, n) != 1)
                        continue;
                    int x = m * m - n * n, y = 2 * m * n;
                    add(counts, x, y);
                    add(counts, y, x);
                }
            }
            int total = 0;
            for (int c = 1; c <= limit; c++) {
                total += counts[c];
                if (total > 1_000_000) {
                    System.out.println(c);
                    return;
                }
            }
        }
    }
}
