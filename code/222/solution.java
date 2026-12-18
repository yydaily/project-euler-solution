class Solver {
    static double gap(int a, int b) {
        return Math.sqrt(200 * (a + b - 50));
    }

    public static void main(String[] args) {
        // The even and odd chains meet at 30 and 31, with 50 and 49 at the ends.
        double length = 50 + 49 + gap(30, 31);
        for (int r = 30; r <= 48; r++) length += gap(r, r + 2);
        System.out.println(Math.round(1000 * length));
    }
}
