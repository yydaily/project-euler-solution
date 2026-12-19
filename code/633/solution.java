class Solver {
    static double density(int limit, int k) {
        final double pi = Math.PI;
        boolean[] composite = new boolean[limit+1];
        double[] d = new double[k+1];
        d[0] = 6/(pi*pi);
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            if (p <= limit/p)
                for (int i = p*p; i <= limit; i += p) composite[i] = true;
            double w = 1.0/((double)p*p-1);
            for (int j = k; j > 0; --j) d[j] += d[j-1]*w;
        }
        return d[k];
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.4e%n", density(10000000, 7));
    }
}
