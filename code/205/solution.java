import java.util.Locale;

class Solver {
    static long[] distribution(int dice, int sides) {
        long[] ways = {1};
        for (int i = 0; i < dice; i++) {
            long[] next = new long[ways.length + sides];
            for (int score = 0; score < ways.length; score++) {
                for (int face = 1; face <= sides; face++) {
                    next[score + face] += ways[score];
                }
            }
            ways = next;
        }
        return ways;
    }

    public static void main(String[] args) {
        long[] peter = distribution(9, 4);
        long[] colin = distribution(6, 6);
        long wins = 0, lower = 0, peterTotal = 0;
        for (int s = 0; s < peter.length; s++) {
            wins += peter[s] * lower;  // Add equal scores only after counting wins.
            lower += colin[s];
            peterTotal += peter[s];
        }
        System.out.printf(Locale.ROOT, "%.7f%n", (double) wins / (peterTotal * lower));
    }
}
