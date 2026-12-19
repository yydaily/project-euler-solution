class Solver {
    static double solve(int n) {
        // Normalize the expected rank by n+1.
        double value = 0.5;
        for (int i = n-1; i > 0; i--) {
            int k = (int)(value*(i+1));
            if (k == 0) break;
            value -= (value-(k+1)/(2.0*(i+1)))*k/i;
        }
        return (n+1)*value;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve(1000000));
    }
}
