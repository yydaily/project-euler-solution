import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    static final String START = ".RBB" + "RRBB" + "RRBB" + "RRBB";
    static final String TARGET = ".BRB" + "BRBR" + "RBRB" + "BRBR";
    static final int MOD = 100_000_007;
    static final int[] STEPS = {1, -1, 4, -4};

    record Move(String board, char letter) {}

    static List<Move> moves(String board) {
        int blank = board.indexOf('.');
        char[] cells = board.toCharArray();
        List<Move> result = new ArrayList<>(4);
        // The letter describes the tile, which moves opposite to the blank.
        for (int i = 0; i < STEPS.length; ++i) {
            int tile = blank + STEPS[i];
            if (tile < 0 || tile >= 16 || (i < 2 && tile / 4 != blank / 4)) continue;
            cells[blank] = cells[tile];
            cells[tile] = '.';
            result.add(new Move(new String(cells), "LRUD".charAt(i)));
            cells[tile] = cells[blank];
            cells[blank] = '.';
        }
        return result;
    }

    static long visit(String board, long checksum, Map<String, Integer> distance) {
        if (board.equals(TARGET)) return checksum;
        long total = 0;
        for (Move next : moves(board)) {
            if (distance.getOrDefault(next.board(), -1) == distance.get(board) - 1) {
                total += visit(next.board(), (243 * checksum + next.letter()) % MOD, distance);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        Map<String, Integer> distance = new HashMap<>();
        ArrayDeque<String> queue = new ArrayDeque<>();
        distance.put(TARGET, 0);
        queue.add(TARGET);
        while (!distance.containsKey(START)) {
            String board = queue.remove();
            for (Move next : moves(board)) {
                if (distance.putIfAbsent(next.board(), distance.get(board) + 1) == null) {
                    queue.add(next.board());
                }
            }
        }
        System.out.println(visit(START, 0, distance));
    }
}
