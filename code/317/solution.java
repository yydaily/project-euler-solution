class Solver {
    static double volume(double height, double speed, double gravity) {
        double scale = speed * speed / gravity;
        double peak = height + scale / 2;
        return Math.PI * scale * peak * peak;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.4f%n", volume(100, 20, 9.81));
    }
}
