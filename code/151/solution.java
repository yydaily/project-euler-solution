import java.util.HashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

class Solver {
    static final Map<List<Integer>, Double> memo = new HashMap<>();

    static double expected(int[] sheets) {
        // Counts of A2, A3, A4 and A5.
        List<Integer> key = List.of(sheets[0], sheets[1], sheets[2], sheets[3]);
        if (key.equals(List.of(0, 0, 0, 1))) return 0;  // Exclude the last batch.
        Double cached = memo.get(key);
        if (cached != null) return cached;
        int total = 0;
        for (int count : sheets) total += count;
        double result = total == 1 ? 1.0 : 0.0;
        for (int i = 0; i < 4; ++i) {
            if (sheets[i] == 0) continue;
            int[] next = sheets.clone();
            --next[i];
            for (int j = i + 1; j < 4; ++j) ++next[j];
            result += (double) sheets[i] / total * expected(next);
        }
        memo.put(key, result);
        return result;
    }

    public static void main(String[] args) {
        System.out.printf(Locale.ROOT, "%.6f%n", expected(new int[]{1, 1, 1, 1}));
    }
}
