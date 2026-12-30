class Solver {
    static double harmonic(int n) {
        if (n < 100) {
            double h = 0;
            for (int i = 1; i <= n; ++i) h += 1.0/i;
            return h;
        }
        double x = 1.0/n;
        return Math.log(n) + 0.57721566490153286 + x/2 - x*x/12 + x*x*x*x/120;
    }

    static int leading(int n) {
        if (n <= 12) {
            long num = 0, den = 1;
            for (int i = 1; i <= n; ++i) {
                num = num*i + den;
                den *= i;
            }
            den <<= n;
            int digits = 0;
            while (digits < 1000000) {
                num *= 10;
                digits = 10*digits + (int)(num/den);
                num %= den;
            }
            return digits;
        }
        // Remove the large integer part before converting to floating point.
        double part = n*301029995L % 1000000000 / 1e9 + n*6.639811952137389e-10;
        double exponent = Math.log10(harmonic(n)) - part;
        return (int)Math.pow(10, 6 + exponent - Math.floor(exponent));
    }

    public static void main(String[] args) {
        System.out.println(leading(123456789));
    }
}
