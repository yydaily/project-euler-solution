import java.util.HashMap;
import java.util.Locale;
import java.util.Map;

class Solver {
    static final int TURNS = 50;

    static void add(Map<String, double[]> next, String key, int delta, int count, double[] scores, int turn) {
        double[] dest = next.computeIfAbsent(key, k -> new double[2 * TURNS + 1]);
        for (int j = TURNS - turn; j <= TURNS + turn; ++j)
            dest[j + delta] += scores[j] * count / 10;
    }

    static double expected() {
        // Larry's order, labelled by Robin's FIFO positions. '0' means Larry only.
        Map<String, double[]> dp = new HashMap<>();
        double[] initial = new double[2 * TURNS + 1];
        initial[TURNS] = 1;
        dp.put("", initial);
        for (int turn = 0; turn < TURNS; ++turn) {
            Map<String, double[]> next = new HashMap<>();
            for (Map.Entry<String, double[]> entry : dp.entrySet()) {
                String state = entry.getKey();
                double[] scores = entry.getValue();
                int size = state.length();
                for (char label = '1'; label <= '0' + size; ++label) {
                    int pos = state.indexOf(label);
                    int i = Math.max(pos, 0);
                    String key = state.substring(0, i) + state.substring(i + 1) + label;
                    add(next, key, pos >= 0 ? 0 : -1, 1, scores, turn);
                }

                // Robin misses. A full queue loses its oldest label.
                char[] labels = state.toCharArray();
                if (size == 5)
                    for (int i = 0; i < size; ++i)
                        if (labels[i] > '0')
                            --labels[i];
                String shifted = new String(labels);
                int unseen = 10 - size;
                for (int i = 0; i < size; ++i) {
                    if (state.charAt(i) == '0') {
                        String key = shifted.substring(0, i) + shifted.substring(i + 1) + '5';
                        add(next, key, 1, 1, scores, turn);
                        --unseen;
                    }
                }
                if (size == 5)
                    shifted = shifted.substring(1);
                if (unseen > 0)
                    add(next, shifted + (char) ('1' + shifted.length()), 0, unseen, scores, turn);
            }
            dp = next;
        }
        double result = 0;
        for (double[] scores : dp.values())
            for (int j = 0; j <= 2 * TURNS; ++j)
                result += Math.abs(j - TURNS) * scores[j];
        return result;
    }

    public static void main(String[] args) {
        System.out.printf(Locale.ROOT, "%.8f%n", expected());
    }
}
