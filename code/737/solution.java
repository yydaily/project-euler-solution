class Solver {
    static int solve(int loops) {
        final double pi = Math.PI, target = 2 * pi * loops;
        final int scale = 1 << 20;
        double h = 0, angle = 0, hError = 0, angleError = 0;
        boolean finish = false;
        int i = 1;
        while (true) {
            // Approximate each odd-sized block by its central angle.
            int size = finish ? 1 : 2*(i/scale)+1;
            int m = i + size/2;
            if (i < scale) {
                double term = 1.0/i - hError;
                double updated = h + term;
                hError = (updated-h) - term;
                h = updated;
            } else {
                h = Math.log(m) + 0.5772156649015329 + 0.5/m;
            }

            double z = (1-h/(4.0*m))/((m+1)*h+1);
            double increment = size*Math.asin(Math.sqrt(z));
            if (size > 1 && angle + increment + pi/2 >= target - 1e-6) {
                finish = true;
                continue;
            }
            if (size == 1 && angle + pi/2 > target && angle + Math.acos(Math.sqrt(h/i)/2) > target)
                return i + 1;
            double term = increment - angleError;
            double updated = angle + term;
            angleError = (updated-angle) - term;
            angle = updated;
            i += size;
        }
    }

    public static void main(String[] args) {
        System.out.println(solve(2020));
    }
}
