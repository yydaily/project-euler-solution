class Solver {
    public static void main(String[] args) {
        double radius = 6, pi = Math.acos(-1);
        double slope = Math.tan(40 * pi / 180);
        int intervals = 256;
        double step = pi / (2 * intervals);
        double[] sine2 = new double[intervals + 1];
        for (int i = 0; i <= intervals; i++) {
            double s = Math.sin(i * step);
            sine2[i] = s * s;
        }
        double scale = radius * radius * radius * slope;
        double total = 0;
        for (int k = (int) Math.ceil(Math.sqrt(2 * pi * scale / 3)); k * k <= 32 * scale / 9; k++) {
            double lo = 0, hi = radius;
            for (int j = 0; j < 50; j++) {
                double x = (lo + hi) / 2;
                double sum = 0;
                for (int i = 0; i <= intervals; i++) {
                    int w = i == 0 || i == intervals ? 1 : 2 + 2 * (i % 2);
                    double u = radius * radius - x * x * sine2[i];
                    sum += w * Math.sqrt(u) * (u + 3 * x * x * (1 - sine2[i]));
                }
                if (4 * slope * step * sum / 9 < k * k) lo = x;
                else hi = x;
            }
            total += (lo + hi) / 2;
        }
        System.out.printf(java.util.Locale.ROOT, "%.9f%n", total);
    }
}
