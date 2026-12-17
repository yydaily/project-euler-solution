import java.util.ArrayList;
import java.util.List;

class Solver {
    public static void main(String[] args) {
        final int limit = 100;
        // Zero represents an unused slot. Equal scores on different beds stay distinct.
        List<Integer> scores = new ArrayList<>(List.of(0, 25, 50));
        int[] finishes = new int[limit];
        finishes[50] = 1;
        for (int i = 1; i <= 20; i++) {
            for (int m = 1; m <= 3; m++)
                scores.add(i * m);
            finishes[2 * i] = 1;
        }
        for (int i = 1; i < limit; i++)
            finishes[i] += finishes[i - 1];

        int total = 0;
        for (int i = 0; i < scores.size(); i++) {
            for (int j = i; j < scores.size(); j++) {
                int remaining = limit - 1 - scores.get(i) - scores.get(j);
                if (remaining >= 0)
                    total += finishes[remaining];
            }
        }
        System.out.println(total);
    }
}
