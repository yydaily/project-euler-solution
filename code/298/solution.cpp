#include <array>
#include <cmath>
#include <iomanip>
#include <iostream>
#include <string>
#include <unordered_map>

using namespace std;
const int TURNS = 50;
using Scores = array<double, 2 * TURNS + 1>;

double expected() {
    // Larry's order, labelled by Robin's FIFO positions. '0' means Larry only.
    unordered_map<string, Scores> dp;
    dp[""][TURNS] = 1;
    for (int turn = 0; turn < TURNS; ++turn) {
        unordered_map<string, Scores> next;
        for (const auto& entry : dp) {
            const auto& state = entry.first;
            const auto& scores = entry.second;
            int size = state.size();
            auto add = [&](const string& key, int delta, int count) {
                auto& dest = next[key];
                for (int j = TURNS - turn; j <= TURNS + turn; ++j)
                    dest[j + delta] += scores[j] * count / 10;
            };

            for (char label = '1'; label <= '0' + size; ++label) {
                auto pos = state.find(label);
                string key = state;
                bool hit = pos != string::npos;
                key.erase(hit ? pos : 0, 1);
                add(key + label, hit ? 0 : -1, 1);
            }

            // Robin misses. A full queue loses its oldest label.
            string shifted = state;
            if (size == 5)
                for (char& c : shifted)
                    if (c > '0')
                        --c;
            int unseen = 10 - size;
            for (int i = 0; i < size; ++i) {
                if (state[i] == '0') {
                    string key = shifted;
                    key.erase(i, 1);
                    add(key + '5', 1, 1);
                    --unseen;
                }
            }
            if (size == 5)
                shifted.erase(0, 1);
            if (unseen > 0)
                add(shifted + (char) ('1' + shifted.size()), 0, unseen);
        }
        dp.swap(next);
    }
    double result = 0;
    for (const auto& entry : dp)
        for (int j = 0; j <= 2 * TURNS; ++j)
            result += abs(j - TURNS) * entry.second[j];
    return result;
}

int main() {
    cout << fixed << setprecision(8) << expected() << '\n';
}
