import React from 'react';

function TodoList({ todos, onToggleTodo, onDeleteTodo }) {
  return (
    <ul className="todo-list">
      {todos.length === 0 ? (
        <p>Aucune tâche pour l'instant.</p>
      ) : (
        todos.map(todo => (
          <li key={todo.id} className={todo.completed ? 'completed' : ''}>
            <input
              type="checkbox"
              checked={todo.completed}
              onChange={() => onToggleTodo(todo.id, todo.completed)}
            />
            <span>{todo.title}</span>
            <button onClick={() => onDeleteTodo(todo.id)}>Supprimer</button>
          </li>
        ))
      )}
    </ul>
  );
}

export default TodoList;