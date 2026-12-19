class Solver {
    static double expectation() {
        // For a fixed colour, condition each draw on missing it so far.
        double absent = 1.0;
        for (int i = 0; i < 20; i++)
            absent *= (60.0-i)/(70-i);
        return 7*(1-absent);
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.9f%n", expectation());
    }
}
