class Solver {
    static long cards(int capacity, int rooms) {
        long need = 1;  // Last door to the exit.
        for (int i = 0; i < rooms; ++i) {
            long trips = need > 1 ? (need - 2) / (capacity - 2) : 0;
            need += 2 * trips + 1;
        }
        return need;
    }

    static long solve() {
        long total = 0;
        for (int c = 3; c <= 40; ++c) total += cards(c, 30);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
