class Solver {
    static double probability(double a, double b) {
        double c = Math.hypot(a, b);
        double pi = Math.PI;
        double meanA = (a/b)*Math.log(c/a);
        double meanB = (b/a)*Math.log(c/b);
        return (pi - meanA - meanB)/(2*pi);
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", probability(30, 40));
    }
}
