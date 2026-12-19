class Solver {
    static double expected(double x) {
        return 1 + (2.0 / 3) * Math.log(x) - (2.0 / 9) * (1 - 1 / (x * x * x));
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", expected(40));
    }
}
