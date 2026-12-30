class Solver {
    public static void main(String[] args) {
        int n = 10000000, limit = n / 2;
        // 2 marks numbers with no prime factor processed yet.
        byte[] mu = new byte[limit + 1];
        java.util.Arrays.fill(mu, (byte) 2);
        mu[1] = 1;
        for (int p = 2; p <= limit; ++p) {
            if (mu[p] != 2) continue;
            for (int i = p; i <= limit; i += p) mu[i] = (byte) (mu[i] == 2 ? -1 : -mu[i]);
            if (p <= limit / p)
                for (int i = p*p; i <= limit; i += p*p) mu[i] = 0;
        }

        // Adding pairs with larger coordinate j increases A by H(j-1)/j.
        int last = 0;
        double h = 0, a = 0, sum = 0;
        for (int d = limit; d > 0; --d) {
            if (mu[d] == 0) continue;
            int t = n / d;
            while (last < t) {
                double u = 1.0 / ++last;
                a += h * u;
                h += u;
            }
            sum += mu[d] * a / d / d;
        }
        sum += n / 2.0 - 1;
        System.out.printf(java.util.Locale.ROOT, "%.4f%n", sum);
    }
}
