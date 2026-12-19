class Solver {
    static double expected(int n) {
        double total = 0;
        for (int i = 2; i <= n; ++i) {
            // An insertion of rank r < i costs 2^(r-1) moves.
            total += ((1L << (i-1))-1)/(double)i;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.2f%n", expected(30));
    }
}
