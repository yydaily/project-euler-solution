class Solver {
    static double solve(int n) {
        double sum = 0, correction = 0;
        long count = 0;
        for (int a = 1; 2*a <= n; a++) {
            for (int b = a; a+b <= n; b++) {
                double group = 0;
                for (int c = b; c < a+b; c++) {
                    double s = (a+b+c)*0.5;
                    double x = s-a, y = s-b, z = s-c;
                    double r2 = x*y*z/s;
                    double u = Math.sqrt(y*z/(b*c)), v = Math.sqrt(x*z/(a*c));
                    double first = (1-u)/(1+u), second = (1-v)/(1+v);
                    double third = Math.max(first*first, second);
                    group += r2*(1+first*first+third*third);
                }
                // Compensate when accumulating rows of very different magnitudes.
                double add = group-correction;
                double next = sum+add;
                correction = (next-sum)-add;
                sum = next;
                count += a;
            }
        }
        return Math.PI*sum/count;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.5f%n", solve(1803));
    }
}
