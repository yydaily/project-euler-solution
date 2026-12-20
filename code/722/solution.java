class Solver {
    static double solve() {
        double t = -Math.log1p(-1.0 / (1 << 25));
        double zeta = 0, factorial = 1;
        for (int j = 32; j >= 1; --j) zeta += 1 / Math.pow((double) j, 16);
        for (int i = 2; i <= 15; ++i) factorial *= i;
        return factorial * zeta / Math.pow(t, 16);
    }

    public static void main(String[] args) {
        String result = String.format(java.util.Locale.ROOT, "%.12e", solve());
        System.out.println(result.replace("e+", "e"));
    }
}
