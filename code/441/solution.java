class Solver {
    public static void main(String[] args) {
        int n = 10000000, limit = n / 2;
        int[] mu = new int[limit + 1];
        mu[1] = 1;
        for (int i = 1; i <= limit; i++)
            if (mu[i] != 0)
                for (int j = i + i; j <= limit; j += i) mu[j] -= mu[i];

        int last = 0, half = 0;
        double h = 0, h2 = 0, a = 0, a2 = 0, sum = 0;
        // Decreasing d makes both harmonic sum limits nondecreasing.
        for (int d = limit; d > 0; d--) {
            if (mu[d] == 0) continue;
            int t = n / d;
            while (last < t) {
                double u = 1.0 / ++last;
                h += u;
                h2 += u * u;
            }
            while (half < t / 2) {
                double u = 1.0 / ++half;
                a += u;
                a2 += u * u;
            }
            double term = (h * h - h2 + n * a2) / 2 - d * a;
            sum += mu[d] * term / d / d;
        }
        System.out.printf(java.util.Locale.ROOT, "%.4f%n", sum);
    }
}
