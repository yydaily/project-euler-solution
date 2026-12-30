#include <iostream>
#include <algorithm>
#include <stdexcept>
#include <vector>

using namespace std;
using i64 = long long;

struct Entry {
    int width, offset;
};

vector<vector<Entry>> profiles(int limit) {
    vector<vector<Entry>> rows = {{{1, 0}}, {{3, -1}}};
    for (int h = 2; (1 << h) <= limit; ++h) {
        int half = 1 << (h - 1);
        vector<Entry> row;
        // Longest path on the left, then on the right. Drop dominated entries.
        for (int side = 0; side < 2; ++side) {
            for (Entry e : rows[h - 1]) {
                int width = e.width + (side == 0 ? half : 2 * half);
                int offset = e.offset - (side == 0 ? h * half - 1 : e.width);
                while (!row.empty() && row.back().offset >= offset) row.pop_back();
                row.push_back({width, offset});
            }
        }
        // Certify the monotonicity used by the two binary searches.
        for (int i = 1; i < int(row.size()); ++i)
            if (row[i - 1].offset - row[i - 1].width > row[i].offset - row[i].width)
                throw logic_error("Non-monotone profile");
        rows.push_back(row);
    }
    return rows;
}

i64 solve(int limit) {
    auto rows = profiles(limit);
    vector<int> left(limit + 2);
    left[1] = 1;
    left[2] = 2;
    int previous = 0;
    i64 total = 0;
    for (int n = 2; n <= limit; ++n) {
        // Rotating the right child up rules out pivots below first.
        int first = 1, hi = n;
        while (first < hi) {
            int mid = (first + hi) / 2;
            if (left[mid] <= previous - n) first = mid + 1;
            else hi = mid;
        }
        int last = n - first;
        int best = previous + n - 1, lower = best;
        for (int h = (int) rows.size() - 1; h >= 0; --h) {
            int size = 1 << h;
            if (size > last) continue;
            int s = min(last, 2 * size - 1);
            int k = n - s;
            if (left[k] >= best) break;
            // Bound any right subtree taller than h.
            int extra = max((h + 1) * (h + 2) / 2, s - size);
            lower = min(lower, max(left[k], (h + 2) * k + extra));
            // Right cost rises as width grows, while left cost falls.
            const auto& row = rows[h];
            int base = h * n;
            auto pivot = [&](int i) { return n - min(row[i].width, last); };
            int lo = 0, end = row.size();
            while (lo < end) {
                int mid = (lo + end) / 2;
                k = pivot(mid);
                if (k + base + row[mid].offset < left[k]) lo = mid + 1;
                else end = mid;
            }
            if (lo > 0) lower = min(lower, left[pivot(lo - 1)]);
            if (lo < int(row.size())) lower = min(lower, pivot(lo) + base + row[lo].offset);

            // For the upper bound, the right cost must cover shorter paths too.
            int i = lower_bound(row.begin() + lo, row.end(), -n,
                                [](Entry e, int x) { return e.offset < x; }) - row.begin();
            if (i > 0) {
                k = pivot(i - 1);
                best = min(best, max(left[k], k + base - n));
            }
            if (i < int(row.size())) best = min(best, pivot(i) + base + row[i].offset);
        }
        if (lower != best) throw logic_error("Unresolved search cost");
        left[n + 1] = n + 1 + best;
        previous = best;
        total += best;
    }
    return total;
}

int main() {
    cout << solve(200000) << '\n';
}
