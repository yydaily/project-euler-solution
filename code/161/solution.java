import java.util.ArrayList;
import java.util.List;

class Solver {
    public static void main(String[] args) {
        final int w = 9, h = 12;
        long[] states = new long[1 << (2 * w)];
        states[0] = 1;
        int[] active = new int[states.length], next = new int[states.length];
        int size = 1;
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

            int count = 0;
            for (int i = 0; i < size; ++i) {
                // pos + popcount(mask) is a multiple of 3, so adjacent layers are disjoint.
                int mask = active[i];
                long ways = states[mask];
                states[mask] = 0;
                if ((mask & 1) != 0) {
                    int target = mask >> 1;
                    if (states[target] == 0) next[count++] = target;
                    states[target] += ways;
                    continue;
                }
                for (int piece : pieces) {
                    if ((mask & piece) != 0) continue;
                    int target = (mask | piece) >> 1;
                    if (states[target] == 0) next[count++] = target;
                    states[target] += ways;
                }
            }
            int[] tmp = active;
            active = next;
            next = tmp;
            size = count;
        }
        System.out.println(states[0]);
    }
}
