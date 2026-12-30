class Solver {
    static double solve(int terms, int digits) {
        double pi = Math.PI;
        double mean = pi*pi/12, ans = 0.75;
        double tail = digits+0.5;
        // Odd harmonics vanish, and multiples of four cancel at the endpoints.
        for (int k = 2; k <= terms; k += 4) {
            double t = pi*k;
            double product = 1;
            int i = 1;
            for (; i <= digits && i <= 128; ++i)
                product *= Math.cos(t/(2.0*i*i));
            // No remaining factor can increase the magnitude.
            if (Math.abs(product) < 1e-15) continue;
            for (; i <= digits; ++i)
                product *= Math.cos(t/(2.0*i*i));
            product *= Math.exp(-t*t/(24*tail*tail*tail));
            ans += (Math.sin(t*(mean-0.5))-Math.sin(t*mean))*product/t;
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(4096, 16384));
    }
}
