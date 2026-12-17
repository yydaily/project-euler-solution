import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

class Solver {
    public static void main(String[] args) {
        final int limit = 1_000_000;
        int[] successor = new int[limit + 1];
        for (int d = 1; d <= limit / 2; d++)
            for (int m = 2 * d; m <= limit; m += d)
                successor[m] += d;

        // 0 = unseen, -1 = finished, positive = 1-based position on this path.
        int[] position = new int[limit + 1];
        List<Integer> path = new ArrayList<>();
        int bestLength = 0, bestMember = 0;
        for (int start = 1; start <= limit; start++) {
            if (position[start] != 0)
                continue;
            path.clear();
            int value = start;
            while (value > 0 && value <= limit && position[value] == 0) {
                path.add(value);
                position[value] = path.size();
                value = successor[value];
            }

            if (value > 0 && value <= limit && position[value] > 0) {
                List<Integer> cycle = path.subList(position[value] - 1, path.size());
                int member = Collections.min(cycle);
                if (cycle.size() > bestLength || (cycle.size() == bestLength && member < bestMember)) {
                    bestLength = cycle.size();
                    bestMember = member;
                }
            }
            for (int node : path)
                position[node] = -1;
        }
        System.out.println(bestMember);
    }
}
