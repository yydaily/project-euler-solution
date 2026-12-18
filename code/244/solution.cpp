#include <algorithm>
#include <iostream>
#include <queue>
#include <string>
#include <unordered_map>
#include <utility>
#include <vector>

const std::string start = ".RBB" "RRBB" "RRBB" "RRBB";
const std::string target = ".BRB" "BRBR" "RBRB" "BRBR";
constexpr int mod = 100'000'007;
using Distances = std::unordered_map<std::string, int>;

std::vector<std::pair<std::string, char>> moves(std::string board) {
    int blank = board.find('.');
    // The letter describes the tile, which moves opposite to the blank.
    const int steps[] = {1, -1, 4, -4};
    std::vector<std::pair<std::string, char>> result;
    for (int i = 0; i < 4; ++i) {
        int tile = blank + steps[i];
        if (tile < 0 || tile >= 16 || (i < 2 && tile / 4 != blank / 4)) continue;
        std::swap(board[blank], board[tile]);
        result.emplace_back(board, "LRUD"[i]);
        std::swap(board[blank], board[tile]);
    }
    return result;
}

long long visit(const std::string& board, long long checksum, const Distances& distance) {
    if (board == target) return checksum;
    long long total = 0;
    int next_distance = distance.at(board) - 1;
    for (const auto& [next, letter] : moves(board)) {
        auto it = distance.find(next);
        if (it != distance.end() && it->second == next_distance) {
            total += visit(next, (243 * checksum + letter) % mod, distance);
        }
    }
    return total;
}

int main() {
    Distances distance{{target, 0}};
    std::queue<std::string> queue;
    queue.push(target);
    while (!distance.count(start)) {
        auto board = queue.front();
        queue.pop();
        int depth = distance.at(board) + 1;
        for (const auto& move : moves(board)) {
            if (distance.emplace(move.first, depth).second) queue.push(move.first);
        }
    }
    std::cout << visit(start, 0, distance) << '\n';
}
