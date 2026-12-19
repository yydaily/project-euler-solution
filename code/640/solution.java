class Solver {
    static double solve(int faces) {
        int states = 1 << (2*faces);
        double[] a = new double[states], b = new double[states];
        while (true) {
            double error = 0;
            for (int mask = 1; mask < states; ++mask) {
                double total = 0;
                for (int x = 1; x <= faces; ++x) {
                    for (int y = 1; y <= faces; ++y) {
                        double v = a[mask ^ (1 << (x-1))];
                        v = Math.min(v, a[mask ^ (1 << (y-1))]);
                        total += Math.min(v, a[mask ^ (1 << (x+y-1))]);
                    }
                }
                b[mask] = 1+total/(faces*faces);
                error = Math.max(error, b[mask]-a[mask]);
            }
            if (error < 1e-11) return b[states-1];
            double[] old = a; a = b; b = old;
        }
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.6f%n", solve(6));
    }
}
