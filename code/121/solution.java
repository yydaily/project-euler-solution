import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        final int turns = 15, maxRed = (turns - 1) / 2;
        long[] weights = new long[maxRed + 1];
        weights[0] = 1;
        long denominator = 1;
        for (int t = 1; t <= turns; t++) {
            denominator *= t + 1;
            // Descending order keeps weights[r - 1] from the previous turn.
            for (int r = Math.min(t, maxRed); r > 0; r--)
                weights[r] += t * weights[r - 1];
        }
        System.out.println(denominator / Arrays.stream(weights).sum());
    }
}
