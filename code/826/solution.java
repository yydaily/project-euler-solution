class Solver {
    static double solve(int limit) {
        boolean[] composite = new boolean[limit];
        for (int p = 2; p*p < limit; ++p) {
            if (composite[p]) continue;
            for (int j = p*p; j < limit; j += p) composite[j] = true;
        }
        double sum = 0;
        int count = 0;
        for (int p = 3; p < limit; p += 2) {
            if (!composite[p]) {
                sum += 1.0/(p+1);
                ++count;
            }
        }
        return (7+8*sum/count)/18;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve(1000000));
    }
}
