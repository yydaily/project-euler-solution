class Solver {
    static double solve(long n) {
        double r = Math.sqrt(3.0)-2, c = 1/(1-r);
        int cut = n < 4096 ? (int)n : 4096;
        double total = 0, power = r;
        for (int i = 2; i <= cut; ++i) {
            power *= r;
            double u = r*r + power*power;
            double v = r*(1+power*power);
            double d = v-u;
            total += (d+power*(1+r*r))/(i*d-v);
        }
        if (n > cut) {
            double a = cut-c, b = n-c;
            total += Math.log(b/a) + (1/b-1/a)/2 + (1/(a*a)-1/(b*b))/12;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(100000000000000L));
    }
}
