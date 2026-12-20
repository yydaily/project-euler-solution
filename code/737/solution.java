class Solver {
    static int solve(int loops) {
        final double pi = Math.PI, target = 2 * pi * loops;
        double h = 0, angle = 0, hError = 0, angleError = 0;
        for (int i = 1; ; ++i) {
            double term = 1.0 / i - hError;
            double updated = h + term;
            hError = (updated - h) - term;
            h = updated;
            if (angle + pi / 2 > target && angle + Math.acos(Math.sqrt(h / i) / 2) > target)
                return i + 1;

            double z = (1 - h / (4.0 * i)) / ((i + 1) * h + 1);
            double x = Math.sqrt(z);
            double delta = i < 100000 ? Math.asin(x) : x * (1 + z * (1.0 / 6 + z * 3 / 40));
            term = delta - angleError;
            updated = angle + term;
            angleError = (updated - angle) - term;
            angle = updated;
        }
    }

    public static void main(String[] args) {
        System.out.println(solve(2020));
    }
}
