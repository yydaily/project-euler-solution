import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        double mean = 1, variance = 0;
        for (int d : new int[]{4, 6, 8, 12, 20}) {
            // Condition on the previous sum, which is the new number of dice.
            double face = (d+1)/2.0;
            variance = mean * (d*d-1)/12.0 + variance * face * face;
            mean *= face;
        }
        System.out.printf(Locale.ROOT, "%.4f%n", variance);
    }
}
