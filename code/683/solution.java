class Solver {
    static double solve(int n) {
        double pi = Math.PI;
        double total = 0;
        for (int m = 2; m <= n; ++m) {
            double mean = 0, derivative = 0;
            for (int k = 1; k < m; ++k) {
                double s = Math.sin(pi*k/m);
                double z = 4.0/3*s*s;
                double inv = 1/(z*(2-z));
                mean += inv;
                derivative += inv*(inv-1);
            }
            total += mean + 2*(mean*mean + derivative);
        }
        return total;
    }

    public static void main(String[] args) {
        String[] parts = String.format(java.util.Locale.ROOT, "%.8e", solve(500)).split("e");
        System.out.println(parts[0]+"e"+Integer.parseInt(parts[1]));
    }
}
