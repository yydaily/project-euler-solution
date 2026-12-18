#include <iostream>
#include <string>
#include <unordered_map>
#include <vector>

using namespace std;
using Counts = unordered_map<string, long long>;
const long long MOD = 10000000000LL;

// Balanced parentheses enumerate noncrossing matchings in cyclic order.
vector<vector<int>> matchings(int degree) {
    vector<vector<int>> result;
    for (int mask = 0; mask < (1 << degree); ++mask) {
        vector<int> stack, pairs;
        for (int i = 0; i < degree; ++i) {
            if ((mask >> i) & 1) {
                stack.push_back(i);
            } else {
                if (stack.empty())
                    break;
                pairs.push_back(stack.back());
                pairs.push_back(i);
                stack.pop_back();
            }
        }
        if ((int) pairs.size() == degree)
            result.push_back(pairs);
    }
    return result;
}

Counts advanceVertex(const Counts& dp, int pos, int incoming, int outgoing) {
    int size = dp.begin()->first.size();
    vector<int> local, keep, rank(size + outgoing);
    for (int i = 0; i < incoming; ++i)
        local.push_back(pos + i);
    for (int i = 0; i < outgoing; ++i)
        local.push_back(size + outgoing + i);

    // Replace the incoming ends by new frontier ends in reverse cyclic order.
    for (int i = 0; i < pos; ++i)
        keep.push_back(i);
    for (int i = 0; i < outgoing; ++i)
        keep.push_back(size + i);
    for (int i = pos + incoming; i < size; ++i)
        keep.push_back(i);
    for (int i = 0; i < (int) keep.size(); ++i)
        rank[keep[i]] = i;

    Counts next;
    auto options = matchings(incoming + outgoing);
    for (const auto& [state, ways] : dp) {
        vector<int> initial(state.begin(), state.end());
        for (int i = 2 * outgoing - 1; i >= 0; --i)
            initial.push_back(size + i);

        for (const auto& pairs : options) {
            auto mate = initial;
            bool valid = true;
            for (int i = 0; i < (int) pairs.size(); i += 2) {
                int a = local[pairs[i]], b = local[pairs[i + 1]];
                int x = mate[a], y = mate[b];
                if (x == b && (!keep.empty() || i + 2 < (int) pairs.size())) {
                    valid = false;  // Premature cycle.
                    break;
                }
                mate[x] = y;
                mate[y] = x;
            }
            if (valid) {
                string key;
                for (int v : keep)
                    key.push_back((char) rank[mate[v]]);
                auto& count = next[key];
                count = (count + ways) % MOD;
            }
        }
    }
    return next;
}

long long paths(int width, int height) {
    Counts dp = {{"", 1}};
    for (int row = 0; row <= height; ++row) {
        int pos = 0;
        for (int col = 0; col <= width; ++col) {
            int vertical = (col == 0 || col == width) ? 1 : 2;
            int horizontal = (row == 0 || row == height) ? 1 : 2;
            int incoming = (row > 0 ? vertical : 0) + (col > 0 ? horizontal : 0);
            int down = row < height ? vertical : 0;
            int outgoing = down + (col < width ? horizontal : 0);
            dp = advanceVertex(dp, pos, incoming, outgoing);
            pos += down;
        }
    }
    return dp.at("");
}

int main() {
    cout << paths(6, 10) << '\n';
}
