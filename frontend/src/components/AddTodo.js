import React, { useState } from 'react';

function AddTodo({ onAddTodo }) {
  const [title, setTitle] = useState('');

  const handleSubmit = (e) => {
    e.preventDefault();
    if (title.trim()) {
      onAddTodo(title);
      setTitle('');
    }
  };

  return (
    <form onSubmit={handleSubmit} className="add-todo">
      <input
        type="text"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        placeholder="Ajouter une tâche (ex: Ma Première Tâche)"
        required
      />
      <button type="submit">Ajouter</button>
    </form>
  );
}

export default AddTodo;