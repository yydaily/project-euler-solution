class Solver {
    static long solve(long n) {
        long m = (n + 1) / 2;
        long bit = 1;
        while (bit <= m / 2) bit *= 2;

        // (a[k], a[k+1]) for the binary prefix k processed so far.
        long a = 1, b = 2;
        for (bit /= 2; bit > 0; bit /= 2) {
            long middle = a - 3 * b;
            if ((m & bit) != 0) {
                a = middle;
                b *= 2;
            } else {
                a *= 2;
                b = middle;
            }
        }
        return 4 - (n % 2 == 1 ? 3 : 1) * a;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
