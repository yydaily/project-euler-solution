class Solver {
    static double solve(int red, int black) {
        if (red % 2 == 1) return 0;
        double redWins = 1;
        for (int j = 0; j < black; ++j) {
            double x = red + 2*j;
            redWins *= x / (x+1);
        }
        return 1 - redWins;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve(24690, 12345));
    }
}
