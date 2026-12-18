import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    public static void main(String[] args) {
        final int w = 9, h = 12;
        Map<Integer, Long> states = new HashMap<>();
        states.put(0, 1L);
        for (int pos = 0; pos < w * h; ++pos) {
            int row = pos / w, col = pos % w;
            // Bit zero is the current cell. Store the two other squares.
            List<Integer> pieces = new ArrayList<>();
            if (col + 2 < w) pieces.add((1 << 1) | (1 << 2));
            if (row + 2 < h) pieces.add((1 << w) | (1 << (2 * w)));
            if (row + 1 < h && col + 1 < w) {
                pieces.add((1 << 1) | (1 << w));
                pieces.add((1 << 1) | (1 << (w + 1)));
                pieces.add((1 << w) | (1 << (w + 1)));
            }
            if (row + 1 < h && col > 0) pieces.add((1 << (w - 1)) | (1 << w));

            Map<Integer, Long> next = new HashMap<>();
            for (var entry : states.entrySet()) {
                int mask = entry.getKey();
                long ways = entry.getValue();
                if ((mask & 1) != 0) {
                    next.merge(mask >> 1, ways, Long::sum);
                    continue;
                }
                for (int piece : pieces) {
                    if ((mask & piece) == 0) next.merge((mask | piece) >> 1, ways, Long::sum);
                }
            }
            states = next;
        }
        System.out.println(states.get(0));
    }
}
