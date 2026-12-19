class Solver {
    static double length(double a, double b) {
        final int steps = 512;
        double step = 2*Math.PI/steps, total = 0;
        for (int i = 0; i < steps; i++) {
            double t = step*i;
            double c = Math.cos(t), s = Math.sin(t);
            double radius = Math.sqrt(a*a*c*c+b*b*s*s);
            total += a*b*radius/(a*a*s*s+b*b*c*c);
        }
        return step*total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", length(1, 4)+length(3, 4));
    }
}
