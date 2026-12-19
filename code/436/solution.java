import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        // Integrating the two regions split by x = 1/2 gives this closed form.
        double probability = (1 + Math.E * (14 - 5 * Math.E)) / 4;
        System.out.printf(Locale.ROOT, "%.10f%n", probability);
    }
}
