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
        Map<String, Integer> forward = new HashMap<>(), distance = new HashMap<>();
        forward.put(START, 0);
        distance.put(TARGET, 0);
        ArrayDeque<String> front = new ArrayDeque<>(), back = new ArrayDeque<>();
        front.add(START);
        back.add(TARGET);
        ArrayDeque<String> meeting = new ArrayDeque<>();
        if (START.equals(TARGET)) meeting.add(START);
        while (meeting.isEmpty()) {
            boolean fromStart = front.size() <= back.size();
            ArrayDeque<String> layer = fromStart ? front : back;
            Map<String, Integer> current = fromStart ? forward : distance;
            Map<String, Integer> other = fromStart ? distance : forward;
            // Finish the whole layer so all shortest-path intersections survive.
            for (int size = layer.size(); size > 0; --size) {
                String board = layer.remove();
                int depth = current.get(board) + 1;
                for (Move next : moves(board)) {
                    if (current.putIfAbsent(next.board(), depth) != null) continue;
                    layer.add(next.board());
                    if (other.containsKey(next.board())) meeting.add(next.board());
                }
            }
        }

        // Extend distances to the target along all shortest prefixes.
        while (!meeting.isEmpty()) {
            String board = meeting.remove();
            int depth = forward.get(board) - 1;
            for (Move next : moves(board)) {
                if (forward.getOrDefault(next.board(), -2) == depth
                        && distance.putIfAbsent(next.board(), distance.get(board) + 1) == null) {
                    meeting.add(next.board());
                }
            }
        }
        System.out.println(visit(START, 0, distance));
    }
}
